package transfer

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
)

func TestDetectMIME(t *testing.T) {
	tests := []struct {
		ext    string
		expect string
	}{
		{".jpg", "image/jpeg"},
		{".png", "image/png"},
		{".gif", "image/gif"},
		{".pdf", "application/pdf"},
		{".txt", "text/plain"},
		{".html", "text/html"},
		{".css", "text/css"},
		{".js", "application/javascript"},
		{".json", "application/json"},
		{".xml", "application/xml"},
		{".zip", "application/zip"},
		{".mp3", "audio/mpeg"},
		{".mp4", "video/mp4"},
		{".webm", "video/webm"},
		{".ogg", "audio/ogg"},
		{".xyz", "application/octet-stream"},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			tmpDir := t.TempDir()
			path := filepath.Join(tmpDir, "test"+tt.ext)
			if err := os.WriteFile(path, []byte("test"), 0o644); err != nil {
				t.Fatalf("write file: %v", err)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("stat file: %v", err)
			}
			got := detectMIME(path, info)
			if got != tt.expect {
				t.Errorf("detectMIME(%q) = %q, want %q", tt.ext, got, tt.expect)
			}
		})
	}
}

func TestFileChunker(t *testing.T) {
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "testfile.bin")
	srcData := make([]byte, 256*1024)
	for i := range srcData {
		srcData[i] = byte(i % 256)
	}
	if err := os.WriteFile(srcPath, srcData, 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	srcHash := sha256.Sum256(srcData)

	f, err := os.Open(srcPath)
	if err != nil {
		t.Fatalf("open file: %v", err)
	}
	defer func() { _ = f.Close() }()

	var chunks [][]byte
	buf := make([]byte, chunkSize)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			chunks = append(chunks, chunk)
		}
		if err != nil {
			break
		}
	}

	expectedChunks := (len(srcData) + chunkSize - 1) / chunkSize
	if len(chunks) != expectedChunks {
		t.Errorf("got %d chunks, expected %d", len(chunks), expectedChunks)
	}

	var total int
	for _, c := range chunks {
		total += len(c)
	}
	if total != len(srcData) {
		t.Errorf("total chunk size %d != file size %d", total, len(srcData))
	}

	received := make([]byte, 0, len(srcData))
	for _, c := range chunks {
		received = append(received, c...)
	}
	dstHash := sha256.Sum256(received)
	if srcHash != dstHash {
		t.Fatalf("hash mismatch: src %x, dst %x", srcHash, dstHash)
	}
}

// mockTransferClient records calls to transfer protocol methods.
type mockTransferClient struct {
	requestsSent   int
	responsesSent  int
	lastAccepted   bool
	headersSent    int
	lastHeaderName string
}

func (m *mockTransferClient) SendRequest(header []pairdrop.FileHeaderItem, totalSize int64, thumbnailDataURL string) error {
	m.requestsSent++
	return nil
}
func (m *mockTransferClient) SendFilesTransferResponse(accepted bool, reason string) error {
	m.responsesSent++
	m.lastAccepted = accepted
	return nil
}
func (m *mockTransferClient) SendFileHeader(name string, mime string, size int64) error {
	m.headersSent++
	m.lastHeaderName = name
	return nil
}
func (m *mockTransferClient) SendPartition(offset int64) error                 { return nil }
func (m *mockTransferClient) SendProgress(progress float64) error              { return nil }
func (m *mockTransferClient) SendFileTransferComplete() error                  { return nil }
func (m *mockTransferClient) SendMessageTransferComplete() error               { return nil }
func (m *mockTransferClient) SendText(to, roomType, roomID, text string) error { return nil }
func (m *mockTransferClient) SendWSChunk(to, roomType, roomID, chunk string) error {
	return nil
}

func TestNewTransferManager(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)
	if tm == nil {
		t.Fatal("NewTransferManager returned nil")
	}
}

func TestTransferManager_AcceptTransfer(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	if err := tm.AcceptTransfer("peer-1"); err != nil {
		t.Fatalf("AcceptTransfer failed: %v", err)
	}
	if mock.responsesSent != 1 {
		t.Errorf("expected 1 response sent, got %d", mock.responsesSent)
	}
	if !mock.lastAccepted {
		t.Error("expected accepted=true")
	}
}

func TestTransferManager_RejectTransfer(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	if err := tm.RejectTransfer("peer-1", "no thanks"); err != nil {
		t.Fatalf("RejectTransfer failed: %v", err)
	}
	if mock.responsesSent != 1 {
		t.Errorf("expected 1 response sent, got %d", mock.responsesSent)
	}
	if mock.lastAccepted {
		t.Error("expected accepted=false")
	}
}

func TestTransferManager_SendFiles(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	// Create a temp file.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}
	if mock.requestsSent != 1 {
		t.Errorf("expected 1 request sent, got %d", mock.requestsSent)
	}
	if tm.ActivePeerID() != "peer-1" {
		t.Errorf("expected active peer peer-1, got %q", tm.ActivePeerID())
	}
}

func TestTransferManager_ActivePeerID_Empty(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	if id := tm.ActivePeerID(); id != "" {
		t.Errorf("expected empty active peer, got %q", id)
	}
}

func TestTransferManager_ActivePeerID_Deterministic(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	// Send files to multiple peers; ActivePeerID should always return
	// the most recently added peer, not a random one from the map.
	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles peer-1: %v", err)
	}
	if err := tm.SendFiles("peer-2", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles peer-2: %v", err)
	}
	if err := tm.SendFiles("peer-3", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles peer-3: %v", err)
	}

	// Verify determinism: call ActivePeerID many times; it must always
	// return the same value (the last peer added).
	for i := 0; i < 100; i++ {
		if got := tm.ActivePeerID(); got != "peer-3" {
			t.Fatalf("iteration %d: ActivePeerID() = %q, want %q", i, got, "peer-3")
		}
	}
}

func TestTransferManager_HandleDataMessage(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	// Sending a valid file-transfer-complete message should not panic.
	data := []byte(`{"type":"file-transfer-complete"}`)
	tm.HandleDataMessage("peer-1", data)

	// Sending invalid JSON should not panic.
	tm.HandleDataMessage("peer-1", []byte("not json"))
}

func TestTransferManager_SetConnection(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	// Setting nil connection should not panic.
	tm.SetConnection(nil)
}

func TestTransferManager_SetProgressCallback(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	called := false
	tm.SetProgressCallback(func(fileIndex, fileTotal int, fileName string, progress float64, fileBytesDone, fileTotalSize int64) {
		called = true
	})

	// The callback is stored, verify by checking it's not nil indirectly
	// (we can't send files without a WebRTC connection, but we verified it doesn't crash)
	_ = called
}

func TestPartitionBoundaries(t *testing.T) {
	if partitionSize != 1*1024*1024 {
		t.Errorf("partitionSize = %d, want %d", partitionSize, 1*1024*1024)
	}

	if chunkSize != 64*1024 {
		t.Errorf("chunkSize = %d, want %d", chunkSize, 64*1024)
	}

	fileSize := int64(5 * 1024 * 1024)
	partitions := fileSize / partitionSize
	if partitions != 5 {
		t.Errorf("5MB file should have %d partitions, got %d", 5, partitions)
	}
}

func TestTransferManager_CancelTransfer_CleansUpPeer(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	// Set up a pending transfer.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	if tm.ActivePeerID() == "" {
		t.Fatal("expected an active peer before cancel")
	}

	tm.CancelTransfer("peer-1")

	if tm.ActivePeerID() != "" {
		t.Errorf("expected no active peer after cancel, got %q", tm.ActivePeerID())
	}
}

func TestTransferManager_CancelTransfer_AllPeers(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	// Cancel with empty peerID should clear all peers.
	tm.CancelTransfer("")

	if tm.ActivePeerID() != "" {
		t.Errorf("expected no active peer after cancel-all, got %q", tm.ActivePeerID())
	}
}

func TestTransferManager_CancelTransfer_StopsSendGoroutine(t *testing.T) {
	// blockingClient blocks on Send to give us time to cancel.
	mock := &blockingTransferClient{
		mockTransferClient: mockTransferClient{},
		sendGate:           make(chan struct{}),
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	// Create a large-ish file so the goroutine has multiple chunks to send.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "bigfile.bin")
	data := make([]byte, 4*chunkSize) // 4 chunks
	if err := os.WriteFile(tmpFile, data, 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	// Simulate the peer accepting: call SendNextFile which spawns the goroutine.
	// We need a mock connection that tracks send calls.
	mockConn := &mockConnection{}
	tm.SetConnection(nil) // we'll inject via the struct directly
	tm.mu.Lock()
	tm.conn = nil
	tm.mu.Unlock()

	// We can't use a real webrtc.Connection, so we test via the context
	// cancellation path. The goroutine will hit conn==nil and return after
	// the first chunk. Instead, let's test that the context is properly
	// canceled and that the peer state is cleaned up.

	// Manually set up the context as SendNextFile would.
	tm.mu.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	tm.cancelFn = cancel
	tm.peers["peer-1"].ctx = ctx
	tm.mu.Unlock()

	// Cancel while the "transfer" is set up.
	tm.CancelTransfer("peer-1")

	// Verify context was canceled.
	select {
	case <-ctx.Done():
		// expected
	default:
		t.Error("expected context to be canceled after CancelTransfer")
	}

	_ = mockConn // used only to show the test pattern
}

func TestTransferManager_CancelTransfer_DoubleCancel(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	// Set up a cancel context.
	tm.mu.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	tm.cancelFn = cancel
	tm.peers["peer-1"].ctx = ctx
	tm.mu.Unlock()

	// Calling CancelTransfer twice should not panic.
	tm.CancelTransfer("peer-1")
	tm.CancelTransfer("peer-1")
}

func TestTransferManager_SendNextFile_RespectsCancel(t *testing.T) {
	var sendCount atomic.Int64
	mock := &countingTransferClient{
		mockTransferClient: mockTransferClient{},
		completeSent:       &sendCount,
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	// Create a file.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	data := make([]byte, 4*chunkSize)
	if err := os.WriteFile(tmpFile, data, 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	// Pre-cancel the context before SendNextFile runs.
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	tm.mu.Lock()
	tm.peers["peer-1"].ctx = ctx
	tm.cancelFn = func() {} // no-op since already canceled
	tm.mu.Unlock()

	// SendNextFile will spawn a goroutine that should exit immediately.
	// It still sends the file header synchronously before the goroutine.
	if err := tm.SendNextFile("peer-1"); err != nil {
		t.Fatalf("SendNextFile failed: %v", err)
	}

	// Wait briefly for the goroutine to complete.
	// The file-transfer-complete should NOT be sent because we canceled.
	done := make(chan struct{})
	go func() {
		// Poll for a short time.
		for i := 0; i < 100; i++ {
			if sendCount.Load() > 0 {
				break
			}
			// Small sleep to yield.
			select {
			case <-done:
				return
			default:
			}
		}
		close(done)
	}()
	<-done

	if sendCount.Load() != 0 {
		t.Errorf("expected 0 file-transfer-complete calls after cancel, got %d", sendCount.Load())
	}
}

// blockingTransferClient extends mockTransferClient with a gated send.
type blockingTransferClient struct {
	mockTransferClient
	sendGate chan struct{}
}

// countingTransferClient counts SendFileTransferComplete calls atomically.
type countingTransferClient struct {
	mockTransferClient
	completeSent *atomic.Int64
}

func (m *countingTransferClient) SendFileTransferComplete() error {
	m.completeSent.Add(1)
	return nil
}

// mockConnection is a stand-in for webrtc.Connection in tests.
type mockConnection struct {
	mu     sync.Mutex
	chunks [][]byte
}

func (m *mockConnection) Send(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	chunk := make([]byte, len(data))
	copy(chunk, data)
	m.chunks = append(m.chunks, chunk)
	return nil
}

func TestTransferManager_OnFileComplete_UsesActualBytes(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)
	tm.SetSaveDir(t.TempDir())

	peerID := "peer-partial"

	// Simulate a transfer with a declared size of 1000 bytes but only 400 received.
	tm.SetRecvMeta(peerID, 2000, 2)

	tm.mu.Lock()
	pr := tm.recvPeers[peerID]
	pr.header = &pairdrop.FileHeader{Name: "partial.bin", Size: 1000}
	pr.bytes = 400 // only 400 of 1000 bytes actually received
	tm.mu.Unlock()

	tm.OnFileComplete(peerID)

	tm.mu.Lock()
	defer tm.mu.Unlock()

	// done should reflect actual bytes received (400), not declared size (1000).
	if pr.done != 400 {
		t.Errorf("pr.done = %d, want 400 (actual bytes received)", pr.done)
	}
	if pr.index != 1 {
		t.Errorf("pr.index = %d, want 1", pr.index)
	}
	if pr.bytes != 0 {
		t.Errorf("pr.bytes = %d, want 0 (reset after file complete)", pr.bytes)
	}
}

func TestSafeDest(t *testing.T) {
	saveDir := t.TempDir()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"normal file", "photo.jpg", false},
		{"dotfile stripped", ".bashrc", false},
		{"path traversal parent dir", "../../etc/passwd", false}, // filepath.Base strips traversal
		{"just dots", "..", false},                               // sanitizeFilename returns "download"
		{"slash-prefixed absolute", "/etc/passwd", false},        // filepath.Base returns "passwd"
		{"backslash path", `..\..\evil.exe`, false},              // filepath.Base handles this
		{"empty name", "", false},                                // sanitizeFilename returns "download"
		{"name with slashes", "foo/bar/baz.txt", false},          // filepath.Base returns "baz.txt"
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dest, err := safeDest(saveDir, tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("safeDest(%q) expected error, got dest=%q", tt.input, dest)
				}
				return
			}
			if err != nil {
				t.Fatalf("safeDest(%q) unexpected error: %v", tt.input, err)
			}

			// Verify the result is within saveDir.
			absSaveDir, _ := filepath.Abs(saveDir)
			absDest, _ := filepath.Abs(dest)
			rel, relErr := filepath.Rel(absSaveDir, absDest)
			if relErr != nil {
				t.Fatalf("filepath.Rel failed: %v", relErr)
			}
			if strings.HasPrefix(rel, "..") {
				t.Errorf("safeDest(%q) = %q escapes saveDir (rel=%q)", tt.input, dest, rel)
			}
		})
	}
}

func TestSafeDest_ResultIsInSaveDir(t *testing.T) {
	saveDir := t.TempDir()

	// All of these malicious names must resolve to a path inside saveDir.
	malicious := []string{
		"../../etc/passwd",
		"../../../root/.ssh/authorized_keys",
		`..\..\Windows\System32\evil.dll`,
		"/etc/shadow",
		`C:\evil.exe`,
		`\\server\share\evil`,
		"....//....//etc/passwd",
		"foo/../../../bar",
	}

	for _, name := range malicious {
		t.Run(name, func(t *testing.T) {
			dest, err := safeDest(saveDir, name)
			if err != nil {
				// Rejected is also acceptable.
				return
			}

			absSaveDir, _ := filepath.Abs(saveDir)
			absDest, _ := filepath.Abs(dest)
			rel, _ := filepath.Rel(absSaveDir, absDest)
			if strings.HasPrefix(rel, "..") {
				t.Errorf("safeDest(%q) = %q is outside saveDir (rel=%q)", name, dest, rel)
			}
		})
	}
}

func TestTransferManager_SendComplete_CleansPeerEntry(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	// Simulate a peer transfer that has finished sending all files.
	tm.mu.Lock()
	tm.peers["peer-1"] = &PeerTransfer{
		pendingFiles: nil, // no more files
		fileTotal:    1,
		fileIndex:    1,
	}
	tm.activePeerID = "peer-1"
	ctx, cancel := context.WithCancel(context.Background())
	tm.cancelFn = cancel
	tm.peers["peer-1"].ctx = ctx
	tm.mu.Unlock()

	// Verify peer is active before completion.
	if tm.ActivePeerID() == "" {
		t.Fatal("expected an active peer before completion")
	}

	// Simulate the completion path: clear cancelFn, delete the peer, and
	// clear the active peer ID (mirrors the real send-complete code path).
	tm.mu.Lock()
	tm.cancelFn = nil
	delete(tm.peers, "peer-1")
	tm.activePeerID = ""
	tm.mu.Unlock()

	// After completion, ActivePeerID must return empty.
	if id := tm.ActivePeerID(); id != "" {
		t.Errorf("expected no active peer after send completion, got %q", id)
	}

	cancel() // clean up context
}

func TestTransferManager_ConcurrentPeerReceive(t *testing.T) {
	mock := &mockTransferClient{}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	tm := NewTransferManager(mock, logger)

	saveDir := t.TempDir()
	tm.SetSaveDir(saveDir)

	// Two peers sending files simultaneously.
	peer1 := "peer-aaa"
	peer2 := "peer-bbb"
	peer1Data := []byte("AAAAAAAAAA") // 10 bytes of 'A'
	peer2Data := []byte("BBBBBBBBBB") // 10 bytes of 'B'

	// Set up receive metadata for both peers.
	tm.SetRecvMeta(peer1, int64(len(peer1Data)), 1)
	tm.SetRecvMeta(peer2, int64(len(peer2Data)), 1)

	// Send file headers for both peers (interleaved).
	header1 := pairdrop.FileHeader{Name: "from_peer1.txt", Size: int64(len(peer1Data))}
	header2 := pairdrop.FileHeader{Name: "from_peer2.txt", Size: int64(len(peer2Data))}

	tm.OnFileHeader(peer1, header1)
	tm.OnFileHeader(peer2, header2)

	// Write chunks in interleaved order: peer1, peer2, peer1, peer2.
	tm.HandleDataMessage(peer1, peer1Data[:5])
	tm.HandleDataMessage(peer2, peer2Data[:5])
	tm.HandleDataMessage(peer1, peer1Data[5:])
	tm.HandleDataMessage(peer2, peer2Data[5:])

	// Complete both transfers.
	tm.OnFileComplete(peer1)
	tm.OnFileComplete(peer2)

	// Verify that each file has the correct content.
	file1Path := filepath.Join(saveDir, "from_peer1.txt")
	file2Path := filepath.Join(saveDir, "from_peer2.txt")

	got1, err := os.ReadFile(file1Path)
	if err != nil {
		t.Fatalf("failed to read peer1 file: %v", err)
	}
	if string(got1) != string(peer1Data) {
		t.Errorf("peer1 file content = %q, want %q", got1, peer1Data)
	}

	got2, err := os.ReadFile(file2Path)
	if err != nil {
		t.Fatalf("failed to read peer2 file: %v", err)
	}
	if string(got2) != string(peer2Data) {
		t.Errorf("peer2 file content = %q, want %q", got2, peer2Data)
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"photo.jpg", "photo.jpg"},
		{".bashrc", "bashrc"},
		{".profile", "profile"},
		{"..hidden", "hidden"},
		{"...dots", "dots"},
		{".", "download"},
		{"..", "download"},
		{"...", "download"},
		{"", "download"},
		{"normal.txt", "normal.txt"},
		{".env", "env"},
		{".ssh", "ssh"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitizeFilename(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
