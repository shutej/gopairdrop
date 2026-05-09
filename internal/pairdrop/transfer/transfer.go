// Package transfer handles file and text transfers over WebRTC data channels.
package transfer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
	"github.com/gopairdrop/gopairdrop/internal/webrtc"
)

const (
	chunkSize     = 64 * 1024       // 64KB chunks
	partitionSize = 1 * 1024 * 1024 // 1MB partitions
)

// ProgressCallback is called with progress updates (0.0 to 1.0).
// bytesDone and totalSize track overall transfer progress.
// fileBytesDone and fileTotalSize track per-file byte progress.
type ProgressCallback func(peerID string, fileIndex, fileTotal int, fileName string, progress float64, bytesDone, totalSize, fileBytesDone, fileTotalSize int64)

// PeerReceive tracks the receive state for a single peer's incoming transfer.
type PeerReceive struct {
	file   *os.File
	header *pairdrop.FileHeader
	bytes  int64
	total  int64 // sum of all file sizes in the current transfer
	done   int64 // bytes completed from prior files
	index  int
	count  int
}

// TransferManager handles file and text transfers.
type TransferManager struct {
	conn         *webrtc.Connection
	client       pairdrop.TransferClient
	logger       *slog.Logger
	handler      *MessageHandler
	progressCB   ProgressCallback
	saveDir      string // directory for saving received files
	mu           sync.Mutex
	peers        map[string]*PeerTransfer
	recvPeers    map[string]*PeerReceive
	activePeerID string             // explicitly tracked active peer
	cancelFn     context.CancelFunc // cancels the active send transfer
}

// PeerTransfer tracks the state of a transfer with a specific peer.
type PeerTransfer struct {
	pendingFiles []pairdrop.FileHeaderItem
	filePaths    []string // original full paths, parallel to pendingFiles
	currentFile  *pairdrop.FileHeaderItem
	currentPath  string // full path of current file being sent
	bytesSent    int64
	bytesDone    int64 // bytes completed from prior files
	bytesTotal   int64
	fileIndex    int
	fileTotal    int
	ctx          context.Context // canceled when the transfer is aborted
}

// NewTransferManager creates a new transfer manager.
// The connection can be set later via SetConnection before sending files.
func NewTransferManager(client pairdrop.TransferClient, logger *slog.Logger) *TransferManager {
	tm := &TransferManager{
		client:    client,
		logger:    logger,
		peers:     make(map[string]*PeerTransfer),
		recvPeers: make(map[string]*PeerReceive),
	}

	tm.handler = NewMessageHandler(tm, logger)

	return tm
}

// SetSaveDir sets the directory where received files are saved.
func (tm *TransferManager) SetSaveDir(dir string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.saveDir = dir
}

// SaveDir returns the directory where received files are saved.
func (tm *TransferManager) SaveDir() string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.saveDir
}

// SetConnection sets the WebRTC connection used for sending data channel chunks.
func (tm *TransferManager) SetConnection(conn *webrtc.Connection) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.conn = conn
}

// HandleDataMessage processes an incoming data channel message from a peer.
// Called by PeerManager.OnDataReceived to route data to the transfer handler.
// The isString flag comes from the WebRTC SCTP text-vs-binary frame type:
// text frames carry JSON control messages, binary frames carry file chunks.
// This matches the reference PairDrop JavaScript client which uses typeof to
// distinguish the two.
func (tm *TransferManager) HandleDataMessage(peerID string, data []byte, isString bool) {
	if isString {
		tm.handler.HandleMessage(peerID, data)
		return
	}
	// Binary data: write to the current receive file.
	tm.writeChunk(peerID, data)
}

// SetProgressCallback sets the progress callback.
func (tm *TransferManager) SetProgressCallback(cb ProgressCallback) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.progressCB = cb
}

// SendFiles initiates a file transfer to the given peer.
func (tm *TransferManager) SendFiles(peerID string, filePaths []string) error {
	files := make([]pairdrop.FileHeaderItem, 0, len(filePaths))
	paths := make([]string, 0, len(filePaths))
	var totalSize int64

	for _, path := range filePaths {
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("stat file %s: %w", path, err)
		}

		mime := detectMIME(path)
		files = append(files, pairdrop.FileHeaderItem{
			Name: info.Name(),
			MIME: mime,
			Size: info.Size(),
		})
		paths = append(paths, path)
		totalSize += info.Size()
	}

	tm.mu.Lock()
	tm.peers[peerID] = &PeerTransfer{
		pendingFiles: files,
		filePaths:    paths,
		bytesTotal:   totalSize,
		fileTotal:    len(files),
		fileIndex:    0,
	}
	tm.activePeerID = peerID
	tm.mu.Unlock()

	// Send transfer request.
	if err := tm.client.SendRequest(files, totalSize, ""); err != nil {
		return fmt.Errorf("send request: %w", err)
	}

	tm.logger.Info("file transfer request sent", "peer", peerID, "files", len(files))
	return nil
}

// SendText sends a text message to a peer.
func (tm *TransferManager) SendText(peerID, roomType, roomID, text string) error {
	return tm.client.SendText(peerID, roomType, roomID, text)
}

// AcceptTransfer accepts an incoming file transfer from the given peer.
func (tm *TransferManager) AcceptTransfer(peerID string) error {
	return tm.client.SendFilesTransferResponse(true, "")
}

// RejectTransfer rejects an incoming file transfer.
func (tm *TransferManager) RejectTransfer(peerID string, reason string) error {
	return tm.client.SendFilesTransferResponse(false, reason)
}

// ActivePeerID returns the peer ID of the active transfer, or empty string.
func (tm *TransferManager) ActivePeerID() string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.activePeerID
}

// SendNextFile sends the next file in the queue.
// It creates an internal cancellation context and launches a single goroutine
// that loops over all pending files. If a goroutine is already running (i.e.
// cancelFn is set), it dequeues and sends only the current file synchronously
// within the existing goroutine. Call CancelTransfer to abort a send in
// progress.
func (tm *TransferManager) SendNextFile(peerID string) error {
	tm.mu.Lock()
	pt, ok := tm.peers[peerID]
	if !ok || len(pt.pendingFiles) == 0 {
		tm.mu.Unlock()
		return nil
	}

	// If a cancel context already exists, the goroutine is already running
	// and will pick up remaining files via its loop. Nothing to do here.
	if tm.cancelFn != nil {
		tm.mu.Unlock()
		return nil
	}

	// Create a cancellation context for this transfer. The single goroutine
	// will loop over all files using this context.
	ctx, cancel := context.WithCancel(context.Background())
	tm.cancelFn = cancel
	pt.ctx = ctx

	conn := tm.conn
	tm.mu.Unlock()

	// Launch a single goroutine that loops over all pending files.
	go tm.sendLoop(peerID, ctx, conn)

	return nil
}

// sendLoop streams all pending files for a peer in a single goroutine.
// It dequeues files under the lock, sends each one, and cleans up when done.
func (tm *TransferManager) sendLoop(peerID string, ctx context.Context, conn *webrtc.Connection) {
	buf := make([]byte, chunkSize)

	for {
		// Dequeue the next file under the lock.
		tm.mu.Lock()
		pt, ok := tm.peers[peerID]
		if !ok || len(pt.pendingFiles) == 0 {
			// No more files — clean up and send transfer-complete.
			tm.cancelFn = nil
			delete(tm.peers, peerID)
			tm.mu.Unlock()
			_ = tm.client.SendMessageTransferComplete()
			return
		}

		currentFile := pt.pendingFiles[0]
		pt.pendingFiles = pt.pendingFiles[1:]
		pt.currentFile = &currentFile

		currentPath := ""
		if len(pt.filePaths) > 0 {
			currentPath = pt.filePaths[0]
			pt.filePaths = pt.filePaths[1:]
		}
		pt.currentPath = currentPath
		pt.bytesSent = 0
		tm.mu.Unlock()

		// Check for cancellation before starting this file.
		select {
		case <-ctx.Done():
			tm.logger.Info("transfer canceled", "peer", peerID, "file", currentFile.Name)
			return
		default:
		}

		// Send file header.
		if err := tm.client.SendFileHeader(currentFile.Name, currentFile.MIME, currentFile.Size); err != nil {
			tm.logger.Error("failed to send header", "error", err)
			return
		}

		// Use the full path if available, otherwise fall back to the name.
		openPath := currentPath
		if openPath == "" {
			openPath = currentFile.Name
		}

		// Open and stream the file.
		if !tm.sendFile(peerID, ctx, conn, pt, currentFile, openPath, buf) {
			return // canceled or error
		}

		// File sent successfully — advance index.
		tm.mu.Lock()
		pt.bytesDone += pt.bytesSent
		pt.fileIndex++
		pt.currentFile = nil
		pt.currentPath = ""
		tm.mu.Unlock()
	}
}

// sendFile streams a single file's chunks over the data channel. It returns
// true if the file was sent successfully, false if canceled or on error.
func (tm *TransferManager) sendFile(
	peerID string,
	ctx context.Context,
	conn *webrtc.Connection,
	pt *PeerTransfer,
	fileInfo pairdrop.FileHeaderItem,
	openPath string,
	buf []byte,
) bool {
	f, err := os.Open(filepath.Clean(openPath))
	if err != nil {
		tm.logger.Error("failed to open file", "error", err)
		return false
	}
	defer func() { _ = f.Close() }()

	partitionOffset := int64(0)

	for {
		// Check for cancellation before each chunk.
		select {
		case <-ctx.Done():
			tm.logger.Info("transfer canceled", "peer", peerID, "file", fileInfo.Name)
			return false
		default:
		}

		n, readErr := f.Read(buf)
		if n > 0 {
			data := make([]byte, n)
			copy(data, buf[:n])

			if conn == nil {
				tm.logger.Error("no connection for sending")
				return false
			}
			if sendErr := conn.Send(data); sendErr != nil {
				tm.logger.Error("failed to send chunk", "error", sendErr)
				return false
			}

			tm.mu.Lock()
			pt.bytesSent += int64(n)
			tm.mu.Unlock()

			partitionOffset += int64(n)

			// Send partition ACK at every 1MB.
			if partitionOffset >= partitionSize {
				if partErr := tm.client.SendPartition(pt.bytesSent); partErr != nil {
					tm.logger.Error("failed to send partition", "error", partErr)
					return false
				}
				partitionOffset = 0
			}

			// Report progress.
			tm.mu.Lock()
			cb := tm.progressCB
			overallDone := pt.bytesDone + pt.bytesSent
			overallTotal := pt.bytesTotal
			tm.mu.Unlock()
			if cb != nil {
				var progress float64
				if overallTotal > 0 {
					progress = float64(overallDone) / float64(overallTotal)
				} else {
					progress = 1.0
				}
				cb(peerID, pt.fileIndex, pt.fileTotal, fileInfo.Name, progress, overallDone, overallTotal, pt.bytesSent, fileInfo.Size)
			}
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			tm.logger.Error("failed to read file", "error", readErr)
			return false
		}
	}

	// Send file-transfer-complete for this file.
	if err := tm.client.SendFileTransferComplete(); err != nil {
		tm.logger.Error("failed to send complete", "error", err)
		return false
	}

	return true
}

// Reset clears all transfer state after a reconnection. It nils the stale
// WebRTC connection, cancels any in-flight send transfer, and closes open
// receive file handles so that the TransferManager is ready for a fresh
// session.
func (tm *TransferManager) Reset() {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.conn = nil

	// Cancel any in-flight send transfer.
	if tm.cancelFn != nil {
		tm.cancelFn()
		tm.cancelFn = nil
	}

	// Clear send peer state.
	for id := range tm.peers {
		delete(tm.peers, id)
	}
	tm.activePeerID = ""

	// Close open receive files and clear receive state.
	for id, pr := range tm.recvPeers {
		if pr.file != nil {
			_ = pr.file.Close()
		}
		delete(tm.recvPeers, id)
	}
}

// CancelTransfer cancels any in-progress send transfer and cleans up state.
func (tm *TransferManager) CancelTransfer(peerID string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.cancelFn != nil {
		tm.cancelFn()
		tm.cancelFn = nil
	}

	if peerID != "" {
		delete(tm.peers, peerID)
		if tm.activePeerID == peerID {
			tm.activePeerID = ""
		}
	} else {
		// Cancel all peers.
		for id := range tm.peers {
			delete(tm.peers, id)
		}
		tm.activePeerID = ""
	}

	tm.logger.Info("transfer canceled", "peer", peerID)
}

// SetRecvMeta configures the expected total size and file count for an
// incoming transfer from a specific peer. Call this when a transfer request
// is accepted so that progress reporting works across multiple files.
func (tm *TransferManager) SetRecvMeta(peerID string, totalSize int64, fileCount int) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	pr := tm.getOrCreateRecvPeer(peerID)
	pr.total = totalSize
	pr.count = fileCount
	pr.done = 0
	pr.index = 0
}

// ClearRecvPeer removes the receive state for a peer, closing any open file.
// Call this when a transfer from the peer completes to avoid stale state on
// subsequent transfers from the same peer.
func (tm *TransferManager) ClearRecvPeer(peerID string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	pr, ok := tm.recvPeers[peerID]
	if !ok {
		return
	}
	if pr.file != nil {
		_ = pr.file.Close()
	}
	delete(tm.recvPeers, peerID)
}

// getOrCreateRecvPeer returns the PeerReceive for the given peer, creating one
// if it doesn't exist. Must be called with tm.mu held.
func (tm *TransferManager) getOrCreateRecvPeer(peerID string) *PeerReceive {
	pr, ok := tm.recvPeers[peerID]
	if !ok {
		pr = &PeerReceive{}
		tm.recvPeers[peerID] = pr
	}
	return pr
}

// OnFileHeader is called when a file header is received from a peer.
// It opens a new file in SaveDir for writing.
func (tm *TransferManager) OnFileHeader(peerID string, header pairdrop.FileHeader) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.logger.Info("received file header", "peer", peerID, "name", header.Name, "size", header.Size)

	pr := tm.getOrCreateRecvPeer(peerID)

	// Close any previously open file (shouldn't happen in normal flow).
	if pr.file != nil {
		_ = pr.file.Close()
		pr.file = nil
	}

	if tm.saveDir == "" {
		tm.logger.Warn("no save directory configured, received files will be discarded")
		pr.header = &header
		return
	}

	// Ensure the save directory exists.
	if err := os.MkdirAll(tm.saveDir, 0o755); err != nil {
		tm.logger.Error("failed to create save directory", "path", tm.saveDir, "error", err)
		pr.header = &header
		return
	}

	dest, err := safeDest(tm.saveDir, header.Name)
	if err != nil {
		tm.logger.Error("unsafe file name rejected", "name", header.Name, "error", err)
		pr.header = &header
		return
	}

	// Avoid overwriting existing files by appending a numeric suffix.
	dest, err = uniquePath(dest)
	if err != nil {
		tm.logger.Error("unable to find unique file name", "path", dest, "error", err)
		pr.header = &header
		return
	}

	f, err := os.Create(filepath.Clean(dest))
	if err != nil {
		tm.logger.Error("failed to create receive file", "path", dest, "error", err)
		pr.header = &header
		return
	}

	pr.file = f
	pr.header = &header
	pr.bytes = 0
}

// OnFileComplete is called when a file transfer from a peer completes.
// It closes the open receive file for that peer.
func (tm *TransferManager) OnFileComplete(peerID string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	pr := tm.getOrCreateRecvPeer(peerID)

	if pr.file != nil {
		_ = pr.file.Close()
		pr.file = nil
	}

	name := ""
	if pr.header != nil {
		name = pr.header.Name
	}
	pr.done += pr.bytes
	pr.index++
	pr.header = nil
	pr.bytes = 0

	tm.logger.Info("file transfer complete", "peer", peerID, "name", name)
}

// OnPartition is called when a partition boundary message is received from a
// sender. It sends back a PartitionReceived ACK so the sender's flow control
// can proceed.
func (tm *TransferManager) OnPartition(peerID string, offset int64) {
	tm.logger.Info("received partition", "peer", peerID, "offset", offset)
	if err := tm.client.SendPartitionReceived(offset); err != nil {
		tm.logger.Error("failed to send partition-received ACK", "peer", peerID, "error", err)
	}
}

// OnPartitionReceived is called when a partition-received ACK arrives from the
// remote peer. This unblocks the sender's flow control for the next partition.
func (tm *TransferManager) OnPartitionReceived(peerID string, offset int64) {
	tm.logger.Info("received partition ACK", "peer", peerID, "offset", offset)
}

// writeChunk writes a binary chunk to the receive file for the given peer.
func (tm *TransferManager) writeChunk(peerID string, data []byte) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	pr, ok := tm.recvPeers[peerID]
	if !ok {
		return
	}

	if pr.file != nil {
		if _, err := pr.file.Write(data); err != nil {
			tm.logger.Error("failed to write chunk", "peer", peerID, "error", err)
		}
	}

	pr.bytes += int64(len(data))

	// Report progress.
	if tm.progressCB != nil && pr.header != nil {
		var progress float64
		overallDone := pr.done + pr.bytes
		overallTotal := pr.total
		if overallTotal > 0 {
			progress = float64(overallDone) / float64(overallTotal)
		} else if pr.header.Size > 0 {
			progress = float64(pr.bytes) / float64(pr.header.Size)
		}
		count := pr.count
		if count == 0 {
			count = 1
		}
		tm.progressCB(peerID, pr.index, count, pr.header.Name, progress, overallDone, overallTotal, pr.bytes, pr.header.Size)
	}
}

// sanitizeFilename strips leading dots from a filename to prevent writing to
// hidden/sensitive dotfiles (e.g. ".bashrc", ".profile") in the download directory.
// If stripping dots leaves an empty name, it falls back to "download".
func sanitizeFilename(name string) string {
	sanitized := strings.TrimLeft(name, ".")
	if sanitized == "" {
		return "download"
	}
	return sanitized
}

// safeDest builds a destination path from a received file name and verifies
// that the result is contained within saveDir. This prevents path-traversal
// attacks where a malicious sender crafts a name (e.g. "../../etc/passwd"
// or "C:\evil.exe" on Windows) to write outside the download directory.
func safeDest(saveDir, name string) (string, error) {
	dest := filepath.Join(saveDir, sanitizeFilename(filepath.Base(name)))
	dest = filepath.Clean(dest)

	// Resolve to absolute paths so Rel produces a reliable answer.
	absSaveDir, err := filepath.Abs(saveDir)
	if err != nil {
		return "", fmt.Errorf("resolve save dir: %w", err)
	}
	absDest, err := filepath.Abs(dest)
	if err != nil {
		return "", fmt.Errorf("resolve dest: %w", err)
	}

	rel, err := filepath.Rel(absSaveDir, absDest)
	if err != nil {
		return "", fmt.Errorf("compute relative path: %w", err)
	}
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path traversal detected: %q resolves outside save directory", name)
	}

	return dest, nil
}

// uniquePath returns a path that does not collide with existing files.
// Given "/dir/photo.jpg" it tries "/dir/photo (1).jpg", "/dir/photo (2).jpg", etc.
// Returns an error if no unique name can be found within 10,000 attempts.
func uniquePath(path string) (string, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path, nil
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 1; i < 10000; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("unable to find unique file name for %q after 10000 attempts", path)
}

// detectMIME detects the MIME type of a file based on its extension.
func detectMIME(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".html", ".htm":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "application/javascript"
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml"
	case ".zip":
		return "application/zip"
	case ".mp3":
		return "audio/mpeg"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ogg":
		return "audio/ogg"
	default:
		return "application/octet-stream"
	}
}

// TransferReceiver defines the callbacks for file transfer events.
type TransferReceiver interface {
	OnFileHeader(peerID string, header pairdrop.FileHeader)
	OnFileComplete(peerID string)
	OnPartition(peerID string, offset int64)
	OnPartitionReceived(peerID string, offset int64)
}

// MessageHandler processes incoming data channel messages.
type MessageHandler struct {
	transfer TransferReceiver
	logger   *slog.Logger
}

// NewMessageHandler creates a new message handler.
func NewMessageHandler(transfer TransferReceiver, logger *slog.Logger) *MessageHandler {
	return &MessageHandler{
		transfer: transfer,
		logger:   logger,
	}
}

// HandleMessage routes incoming messages to the appropriate handler.
func (h *MessageHandler) HandleMessage(peerID string, data []byte) {
	var wrapper struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		h.logger.Warn("failed to parse message", "error", err)
		return
	}

	switch wrapper.Type {
	case string(pairdrop.MessageHeader):
		var header pairdrop.FileHeader
		if err := json.Unmarshal(data, &header); err != nil {
			h.logger.Warn("failed to parse file header", "error", err)
			return
		}
		h.transfer.OnFileHeader(peerID, header)
	case string(pairdrop.MessageFileTransferComplete):
		h.transfer.OnFileComplete(peerID)
	case string(pairdrop.MessagePartition):
		var p pairdrop.Partition
		if err := json.Unmarshal(data, &p); err != nil {
			h.logger.Warn("failed to parse partition message", "error", err)
			return
		}
		h.transfer.OnPartition(peerID, p.Offset)
	case string(pairdrop.MessagePartitionReceived):
		var p pairdrop.PartitionReceived
		if err := json.Unmarshal(data, &p); err != nil {
			h.logger.Warn("failed to parse partition-received message", "error", err)
			return
		}
		h.transfer.OnPartitionReceived(peerID, p.Offset)
	}
}
