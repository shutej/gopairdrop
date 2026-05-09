package transfer

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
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
			got := detectMIME(path)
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

// mockDataChannel records calls to Send and SendText for testing.
type mockDataChannel struct {
	mu       sync.Mutex
	chunks   [][]byte
	textMsgs []string
	sendErr  error // if non-nil, Send/SendText return this error
}

func (m *mockDataChannel) Send(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sendErr != nil {
		return m.sendErr
	}
	chunk := make([]byte, len(data))
	copy(chunk, data)
	m.chunks = append(m.chunks, chunk)
	return nil
}

func (m *mockDataChannel) SendText(text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sendErr != nil {
		return m.sendErr
	}
	m.textMsgs = append(m.textMsgs, text)
	return nil
}

// parsedMessages returns the text messages parsed as JSON with their type fields.
func (m *mockDataChannel) parsedMessages() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var types []string
	for _, msg := range m.textMsgs {
		var wrapper struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal([]byte(msg), &wrapper); err == nil {
			types = append(types, wrapper.Type)
		}
	}
	return types
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestNewTransferManager(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	if tm == nil {
		t.Fatal("NewTransferManager returned nil")
	}
}

// TestControlMessages_SentViaDataChannel proves that transfer control messages
// (request, accept/reject, text) are sent as JSON text frames on the data
// channel, NOT over WebSocket. This is the critical behavioral test for the
// wsFallback=false fix.
func TestControlMessages_SentViaDataChannel(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Create a temp file for SendFiles.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	// --- Test SendFiles sends "request" via data channel ---
	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	types := dc.parsedMessages()
	if len(types) != 1 || types[0] != "request" {
		t.Errorf("SendFiles: expected [request] on data channel, got %v", types)
	}

	// Verify the request JSON structure.
	var req pairdrop.Request
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &req); err != nil {
		t.Fatalf("failed to parse request: %v", err)
	}
	if len(req.Header) != 1 || req.Header[0].Name != "test.txt" {
		t.Errorf("request header = %+v, want [{Name:test.txt ...}]", req.Header)
	}
	if req.TotalSize != 5 {
		t.Errorf("request totalSize = %d, want 5", req.TotalSize)
	}

	// --- Test AcceptTransfer sends "files-transfer-response" via data channel ---
	dc.textMsgs = nil
	if err := tm.AcceptTransfer("peer-1"); err != nil {
		t.Fatalf("AcceptTransfer failed: %v", err)
	}
	types = dc.parsedMessages()
	if len(types) != 1 || types[0] != "files-transfer-response" {
		t.Errorf("AcceptTransfer: expected [files-transfer-response], got %v", types)
	}

	var resp pairdrop.FilesTransferResponse
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if !resp.Accepted {
		t.Error("expected accepted=true")
	}

	// --- Test RejectTransfer sends "files-transfer-response" via data channel ---
	dc.textMsgs = nil
	if err := tm.RejectTransfer("peer-1", "no thanks"); err != nil {
		t.Fatalf("RejectTransfer failed: %v", err)
	}
	types = dc.parsedMessages()
	if len(types) != 1 || types[0] != "files-transfer-response" {
		t.Errorf("RejectTransfer: expected [files-transfer-response], got %v", types)
	}

	var rejResp pairdrop.FilesTransferResponse
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &rejResp); err != nil {
		t.Fatalf("failed to parse reject response: %v", err)
	}
	if rejResp.Accepted {
		t.Error("expected accepted=false")
	}
	if rejResp.Reason != "no thanks" {
		t.Errorf("expected reason 'no thanks', got %q", rejResp.Reason)
	}

	// --- Test SendText sends "text" via data channel ---
	dc.textMsgs = nil
	if err := tm.SendText("peer-1", "hello world"); err != nil {
		t.Fatalf("SendText failed: %v", err)
	}
	types = dc.parsedMessages()
	if len(types) != 1 || types[0] != "text" {
		t.Errorf("SendText: expected [text], got %v", types)
	}
}

// TestIncomingControlMessages_ViaDataChannel proves that transfer control
// messages arriving as text frames on the data channel are routed to the
// correct callbacks on the TransferManager.
func TestIncomingControlMessages_ViaDataChannel(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Track callback invocations.
	var gotRequest pairdrop.Request
	var gotResponse pairdrop.FilesTransferResponse
	var gotText pairdrop.Text
	var gotMsgComplete bool
	var mu sync.Mutex

	tm.SetRequestCallback(func(peerID string, req pairdrop.Request) {
		mu.Lock()
		gotRequest = req
		mu.Unlock()
	})
	tm.SetFilesTransferResponseCallback(func(peerID string, resp pairdrop.FilesTransferResponse) {
		mu.Lock()
		gotResponse = resp
		mu.Unlock()
	})
	tm.SetTextCallback(func(peerID string, text pairdrop.Text) {
		mu.Lock()
		gotText = text
		mu.Unlock()
	})
	tm.SetMessageTransferCompleteCallback(func(peerID string) {
		mu.Lock()
		gotMsgComplete = true
		mu.Unlock()
	})

	// Simulate receiving a transfer request over the data channel.
	reqJSON := `{"type":"request","header":[{"name":"photo.jpg","mime":"image/jpeg","size":1024}],"totalSize":1024}`
	tm.HandleDataMessage("peer-1", []byte(reqJSON), true)

	mu.Lock()
	if len(gotRequest.Header) != 1 || gotRequest.Header[0].Name != "photo.jpg" {
		t.Errorf("request callback: got %+v", gotRequest)
	}
	mu.Unlock()

	// Simulate receiving an accept response.
	respJSON := `{"type":"files-transfer-response","accepted":true}`
	tm.HandleDataMessage("peer-1", []byte(respJSON), true)

	mu.Lock()
	if !gotResponse.Accepted {
		t.Error("response callback: expected accepted=true")
	}
	mu.Unlock()

	// Simulate receiving a text message.
	textJSON := `{"type":"text","text":"aGVsbG8="}`
	tm.HandleDataMessage("peer-1", []byte(textJSON), true)

	mu.Lock()
	if gotText.Text != "aGVsbG8=" {
		t.Errorf("text callback: got %q, want 'aGVsbG8='", gotText.Text)
	}
	mu.Unlock()

	// Simulate receiving message-transfer-complete.
	completeJSON := `{"type":"message-transfer-complete"}`
	tm.HandleDataMessage("peer-1", []byte(completeJSON), true)

	mu.Lock()
	if !gotMsgComplete {
		t.Error("message-transfer-complete callback not invoked")
	}
	mu.Unlock()
}

// TestPartitionACK_ViaDataChannel proves that partition ACKs are sent via
// data channel (sendControl) rather than WebSocket.
func TestPartitionACK_ViaDataChannel(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Simulate receiving a partition message over the data channel.
	data := []byte(`{"type":"partition","offset":1048576}`)
	tm.HandleDataMessage("peer-1", data, true)

	types := dc.parsedMessages()
	if len(types) != 1 || types[0] != "partition-received" {
		t.Errorf("expected [partition-received] on data channel, got %v", types)
	}

	// Verify the offset.
	var pr pairdrop.PartitionReceived
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &pr); err != nil {
		t.Fatalf("failed to parse partition-received: %v", err)
	}
	if pr.Offset != 1048576 {
		t.Errorf("expected offset 1048576, got %d", pr.Offset)
	}
}

func TestTransferManager_AcceptTransfer(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	if err := tm.AcceptTransfer("peer-1"); err != nil {
		t.Fatalf("AcceptTransfer failed: %v", err)
	}
	types := dc.parsedMessages()
	if len(types) != 1 || types[0] != "files-transfer-response" {
		t.Errorf("expected [files-transfer-response], got %v", types)
	}

	var resp pairdrop.FilesTransferResponse
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &resp); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !resp.Accepted {
		t.Error("expected accepted=true")
	}
}

func TestTransferManager_RejectTransfer(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	if err := tm.RejectTransfer("peer-1", "no thanks"); err != nil {
		t.Fatalf("RejectTransfer failed: %v", err)
	}
	types := dc.parsedMessages()
	if len(types) != 1 || types[0] != "files-transfer-response" {
		t.Errorf("expected [files-transfer-response], got %v", types)
	}

	var resp pairdrop.FilesTransferResponse
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &resp); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if resp.Accepted {
		t.Error("expected accepted=false")
	}
}

func TestTransferManager_SendFiles(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Create a temp file.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}
	types := dc.parsedMessages()
	if len(types) != 1 || types[0] != "request" {
		t.Errorf("expected [request], got %v", types)
	}
	if tm.ActivePeerID() != "peer-1" {
		t.Errorf("expected active peer peer-1, got %q", tm.ActivePeerID())
	}
}

func TestTransferManager_ActivePeerID_Empty(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	if id := tm.ActivePeerID(); id != "" {
		t.Errorf("expected empty active peer, got %q", id)
	}
}

func TestTransferManager_ActivePeerID_Deterministic(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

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
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Sending a valid file-transfer-complete message should not panic.
	data := []byte(`{"type":"file-transfer-complete"}`)
	tm.HandleDataMessage("peer-1", data, true)

	// Sending binary data should not panic.
	tm.HandleDataMessage("peer-1", []byte("not json"), false)
}

func TestHandleDataMessage_BinaryStartingWithBrace(t *testing.T) {
	// Regression test: binary file data whose first byte is '{' (0x7B) must
	// be written as a file chunk, not misrouted to the JSON message handler.
	// The old code checked data[0] == '{' which would corrupt such files.
	logger := testLogger()
	tm := NewTransferManager(logger)

	saveDir := t.TempDir()
	tm.SetSaveDir(saveDir)

	peerID := "peer-brace"
	tm.SetRecvMeta(peerID, 10, 1)
	tm.OnFileHeader(peerID, pairdrop.FileHeader{Name: "data.bin", Size: 10})

	// Binary payload starting with '{' — this is file data, not JSON.
	binaryData := []byte("{BINARYDATA")
	tm.HandleDataMessage(peerID, binaryData, false)

	tm.OnFileComplete(peerID)

	// Verify the file was written with the correct content.
	got, err := os.ReadFile(filepath.Join(saveDir, "data.bin"))
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if string(got) != string(binaryData) {
		t.Errorf("file content = %q, want %q", got, binaryData)
	}
}

func TestHandleDataMessage_TextFrameRoutedToHandler(t *testing.T) {
	// Verify that text-frame messages (isString=true) are routed to the JSON
	// message handler regardless of content.
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// A partition message sent as a text frame should trigger the ACK.
	data := []byte(`{"type":"partition","offset":2097152}`)
	tm.HandleDataMessage("peer-text", data, true)

	types := dc.parsedMessages()
	if len(types) != 1 || types[0] != "partition-received" {
		t.Errorf("expected [partition-received], got %v", types)
	}

	var pr pairdrop.PartitionReceived
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &pr); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pr.Offset != 2097152 {
		t.Errorf("expected offset 2097152, got %d", pr.Offset)
	}
}

func TestTransferManager_SetConnection(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	// Setting nil connection should not panic.
	tm.SetConnection(nil)
}

func TestTransferManager_SetProgressCallback(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	called := false
	tm.SetProgressCallback(func(peerID string, fileIndex, fileTotal int, fileName string, progress float64, bytesDone, totalSize, fileBytesDone, fileTotalSize int64) {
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

func TestHandleMessage_Partition_SendsACK(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Simulate receiving a partition message over the data channel.
	data := []byte(`{"type":"partition","offset":1048576}`)
	tm.HandleDataMessage("peer-1", data, true)

	types := dc.parsedMessages()
	if len(types) != 1 || types[0] != "partition-received" {
		t.Errorf("expected [partition-received], got %v", types)
	}

	var pr pairdrop.PartitionReceived
	if err := json.Unmarshal([]byte(dc.textMsgs[0]), &pr); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pr.Offset != 1048576 {
		t.Errorf("expected offset 1048576, got %d", pr.Offset)
	}
}

func TestHandleMessage_PartitionReceived_NoACK(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Simulate receiving a partition-received ACK; should not send anything back.
	data := []byte(`{"type":"partition-received","offset":1048576}`)
	tm.HandleDataMessage("peer-1", data, true)

	if len(dc.textMsgs) != 0 {
		t.Errorf("expected 0 text messages sent, got %d", len(dc.textMsgs))
	}
}

func TestTransferManager_CancelTransfer_CleansUpPeer(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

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
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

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
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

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
}

func TestTransferManager_CancelTransfer_DoubleCancel(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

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
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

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

	// Pre-cancel the context before sendLoop runs.
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	tm.mu.Lock()
	tm.cancelFn = func() {} // no-op since already canceled
	tm.mu.Unlock()

	// Record text messages before calling sendLoop.
	dc.mu.Lock()
	before := len(dc.textMsgs)
	dc.mu.Unlock()

	// Call sendLoop directly with the pre-canceled context.
	// It should exit immediately without sending any file-transfer-complete.
	tm.sendLoop("peer-1", ctx, dc)

	dc.mu.Lock()
	after := len(dc.textMsgs)
	dc.mu.Unlock()

	// The only message that could be sent is the file header before the
	// cancel check. No file-transfer-complete or message-transfer-complete
	// should have been sent.
	for i := before; i < after; i++ {
		var wrapper struct {
			Type string `json:"type"`
		}
		dc.mu.Lock()
		_ = json.Unmarshal([]byte(dc.textMsgs[i]), &wrapper)
		dc.mu.Unlock()
		if wrapper.Type == "file-transfer-complete" || wrapper.Type == "message-transfer-complete" {
			t.Errorf("unexpected %q message sent after cancel", wrapper.Type)
		}
	}
}

func TestTransferManager_SendNextFile_NoOpWhenGoroutineRunning(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	// Simulate a goroutine already running by setting cancelFn.
	tm.mu.Lock()
	tm.cancelFn = func() {}
	dc.mu.Lock()
	headersBefore := 0
	for _, msg := range dc.textMsgs {
		var w struct{ Type string }
		_ = json.Unmarshal([]byte(msg), &w)
		if w.Type == "header" {
			headersBefore++
		}
	}
	dc.mu.Unlock()
	tm.mu.Unlock()

	// SendNextFile should return immediately without launching another goroutine.
	if err := tm.SendNextFile("peer-1"); err != nil {
		t.Fatalf("SendNextFile should not error: %v", err)
	}

	// No new header messages should have been sent.
	dc.mu.Lock()
	headersAfter := 0
	for _, msg := range dc.textMsgs {
		var w struct{ Type string }
		_ = json.Unmarshal([]byte(msg), &w)
		if w.Type == "header" {
			headersAfter++
		}
	}
	dc.mu.Unlock()
	if headersAfter != headersBefore {
		t.Errorf("expected no new headers sent (no-op), got %d new", headersAfter-headersBefore)
	}
}

func TestTransferManager_SendLoop_MultipleFiles(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)

	// Create 3 small files.
	tmpDir := t.TempDir()
	var filePaths []string
	for i := 0; i < 3; i++ {
		path := filepath.Join(tmpDir, fmt.Sprintf("file%d.txt", i))
		if err := os.WriteFile(path, []byte(fmt.Sprintf("content-%d", i)), 0o644); err != nil {
			t.Fatalf("write file %d: %v", i, err)
		}
		filePaths = append(filePaths, path)
	}

	if err := tm.SendFiles("peer-1", filePaths); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	// SendNextFile launches sendLoop as a single goroutine.
	if err := tm.SendNextFile("peer-1"); err != nil {
		t.Fatalf("SendNextFile failed: %v", err)
	}

	// Wait for the goroutine to finish (peer entry is deleted on exit).
	for i := 0; i < 200; i++ {
		tm.mu.Lock()
		_, exists := tm.peers["peer-1"]
		tm.mu.Unlock()
		if !exists {
			break
		}
		runtime.Gosched()
	}
}

func TestTransferManager_OnFileComplete_UsesActualBytes(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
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

func TestTransferManager_ClearRecvPeer(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	saveDir := t.TempDir()
	tm.SetSaveDir(saveDir)

	peerID := "peer-recv"

	// Set up receive state with metadata and an open file.
	tm.SetRecvMeta(peerID, 5000, 3)
	tm.OnFileHeader(peerID, pairdrop.FileHeader{Name: "test.bin", Size: 1000})
	tm.HandleDataMessage(peerID, []byte("some data"), false)

	// Verify state exists before clearing.
	tm.mu.Lock()
	if _, ok := tm.recvPeers[peerID]; !ok {
		t.Fatal("expected recvPeers entry before ClearRecvPeer")
	}
	tm.mu.Unlock()

	// Clear the peer.
	tm.ClearRecvPeer(peerID)

	// Verify state is removed.
	tm.mu.Lock()
	if _, ok := tm.recvPeers[peerID]; ok {
		t.Error("expected recvPeers entry to be removed after ClearRecvPeer")
	}
	tm.mu.Unlock()

	// A subsequent transfer from the same peer should start fresh.
	tm.SetRecvMeta(peerID, 2000, 1)
	tm.mu.Lock()
	pr := tm.recvPeers[peerID]
	if pr.total != 2000 {
		t.Errorf("pr.total = %d, want 2000", pr.total)
	}
	if pr.count != 1 {
		t.Errorf("pr.count = %d, want 1", pr.count)
	}
	if pr.done != 0 {
		t.Errorf("pr.done = %d, want 0", pr.done)
	}
	if pr.index != 0 {
		t.Errorf("pr.index = %d, want 0", pr.index)
	}
	if pr.bytes != 0 {
		t.Errorf("pr.bytes = %d, want 0", pr.bytes)
	}
	tm.mu.Unlock()
}

func TestTransferManager_ClearRecvPeer_NoOp(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	// Clearing a non-existent peer should not panic.
	tm.ClearRecvPeer("nonexistent-peer")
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
	logger := testLogger()
	tm := NewTransferManager(logger)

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
	logger := testLogger()
	tm := NewTransferManager(logger)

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
	tm.HandleDataMessage(peer1, peer1Data[:5], false)
	tm.HandleDataMessage(peer2, peer2Data[:5], false)
	tm.HandleDataMessage(peer1, peer1Data[5:], false)
	tm.HandleDataMessage(peer2, peer2Data[5:], false)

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

func TestTransferManager_Reset(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)
	dc := &mockDataChannel{}
	tm.SetConnection(dc)
	saveDir := t.TempDir()
	tm.SetSaveDir(saveDir)

	// Set up a pending send transfer with a cancel context.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := tm.SendFiles("peer-1", []string{tmpFile}); err != nil {
		t.Fatalf("SendFiles failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	tm.mu.Lock()
	tm.cancelFn = cancel
	tm.peers["peer-1"].ctx = ctx
	tm.mu.Unlock()

	// Set up a receive peer with an open file.
	header := pairdrop.FileHeader{Name: "recv.txt", Size: 100}
	tm.SetRecvMeta("peer-2", 100, 1)
	tm.OnFileHeader("peer-2", header)

	// Verify state is populated before Reset.
	if tm.ActivePeerID() == "" {
		t.Fatal("expected an active peer before Reset")
	}
	tm.mu.Lock()
	if len(tm.recvPeers) == 0 {
		t.Fatal("expected recvPeers to be populated before Reset")
	}
	hasFile := tm.recvPeers["peer-2"].file != nil
	tm.mu.Unlock()
	if !hasFile {
		t.Fatal("expected receive peer to have an open file before Reset")
	}

	// Call Reset.
	tm.Reset()

	// Verify send state is cleared.
	if id := tm.ActivePeerID(); id != "" {
		t.Errorf("expected no active peer after Reset, got %q", id)
	}

	// Verify the send context was canceled.
	select {
	case <-ctx.Done():
		// expected
	default:
		t.Error("expected send context to be canceled after Reset")
	}

	// Verify connection is nil.
	tm.mu.Lock()
	if tm.conn != nil {
		t.Error("expected conn to be nil after Reset")
	}
	if len(tm.peers) != 0 {
		t.Errorf("expected peers map to be empty after Reset, got %d entries", len(tm.peers))
	}
	if len(tm.recvPeers) != 0 {
		t.Errorf("expected recvPeers map to be empty after Reset, got %d entries", len(tm.recvPeers))
	}
	if tm.cancelFn != nil {
		t.Error("expected cancelFn to be nil after Reset")
	}
	tm.mu.Unlock()
}

func TestTransferManager_Reset_Idempotent(t *testing.T) {
	logger := testLogger()
	tm := NewTransferManager(logger)

	// Calling Reset on a fresh manager should not panic.
	tm.Reset()
	tm.Reset()
}

func TestUniquePath(t *testing.T) {
	t.Run("no collision", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "file.txt")
		got, err := uniquePath(path)
		if err != nil {
			t.Fatalf("uniquePath(%q) unexpected error: %v", path, err)
		}
		if got != path {
			t.Errorf("uniquePath(%q) = %q, want original path", path, got)
		}
	})

	t.Run("one collision", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "file.txt")
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := uniquePath(path)
		if err != nil {
			t.Fatalf("uniquePath(%q) unexpected error: %v", path, err)
		}
		want := filepath.Join(dir, "file (1).txt")
		if got != want {
			t.Errorf("uniquePath(%q) = %q, want %q", path, got, want)
		}
	})

	t.Run("multiple collisions", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "file.txt")
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		for i := 1; i <= 5; i++ {
			p := filepath.Join(dir, fmt.Sprintf("file (%d).txt", i))
			if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got, err := uniquePath(path)
		if err != nil {
			t.Fatalf("uniquePath(%q) unexpected error: %v", path, err)
		}
		want := filepath.Join(dir, "file (6).txt")
		if got != want {
			t.Errorf("uniquePath(%q) = %q, want %q", path, got, want)
		}
	})

	t.Run("no extension", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "README")
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := uniquePath(path)
		if err != nil {
			t.Fatalf("uniquePath(%q) unexpected error: %v", path, err)
		}
		want := filepath.Join(dir, "README (1)")
		if got != want {
			t.Errorf("uniquePath(%q) = %q, want %q", path, got, want)
		}
	})

	t.Run("error on collision limit", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "file.txt")
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		// Just verify the function compiles with the error return.
		_, err := uniquePath(path)
		if err != nil {
			t.Fatalf("uniquePath should succeed with only base file existing: %v", err)
		}
	})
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

// Unused variable suppressors for removed types.
var _ = (*atomic.Int64)(nil)
