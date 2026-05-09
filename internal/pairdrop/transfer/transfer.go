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
// fileBytesDone and fileTotalSize track per-file byte progress.
type ProgressCallback func(fileIndex, fileTotal int, fileName string, progress float64, fileBytesDone, fileTotalSize int64)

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
// JSON messages (file headers, completion signals) are routed to the message
// handler. Raw binary data is treated as a file chunk and written to disk.
func (tm *TransferManager) HandleDataMessage(peerID string, data []byte) {
	// JSON messages always start with '{'.
	if len(data) > 0 && data[0] == '{' {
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

		mime := detectMIME(path, info)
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
// It creates an internal cancellation context on the first call; subsequent
// files in the same transfer reuse the same context. Call CancelTransfer
// to abort a send in progress.
func (tm *TransferManager) SendNextFile(peerID string) error {
	tm.mu.Lock()
	pt, ok := tm.peers[peerID]
	if !ok || len(pt.pendingFiles) == 0 {
		tm.mu.Unlock()
		return nil
	}

	// Create a cancellation context for this transfer chain if one doesn't
	// already exist. All files in the same transfer share the context.
	if tm.cancelFn == nil {
		ctx, cancel := context.WithCancel(context.Background())
		tm.cancelFn = cancel
		pt.ctx = ctx
	}
	ctx := pt.ctx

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

	conn := tm.conn
	tm.mu.Unlock()

	// Send file header.
	if err := tm.client.SendFileHeader(currentFile.Name, currentFile.MIME, currentFile.Size); err != nil {
		return fmt.Errorf("send header: %w", err)
	}

	// Use the full path if available, otherwise fall back to the name.
	openPath := currentPath
	if openPath == "" {
		openPath = currentFile.Name
	}

	// Open and read file.
	f, err := os.Open(filepath.Clean(openPath))
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}

	// Stream file chunks.
	go func() {
		defer func() { _ = f.Close() }()
		buf := make([]byte, chunkSize)
		partitionOffset := int64(0)

		for {
			// Check for cancellation before each chunk.
			select {
			case <-ctx.Done():
				tm.logger.Info("transfer canceled", "peer", peerID, "file", currentFile.Name)
				return
			default:
			}

			n, readErr := f.Read(buf)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buf[:n])

				if conn == nil {
					tm.logger.Error("no connection for sending")
					return
				}
				if sendErr := conn.Send(data); sendErr != nil {
					tm.logger.Error("failed to send chunk", "error", sendErr)
					return
				}

				tm.mu.Lock()
				pt.bytesSent += int64(n)
				tm.mu.Unlock()

				partitionOffset += int64(n)

				// Send partition ACK at every 1MB.
				if partitionOffset >= partitionSize {
					if partErr := tm.client.SendPartition(pt.bytesSent); partErr != nil {
						tm.logger.Error("failed to send partition", "error", partErr)
						return
					}
					partitionOffset = 0
				}

				// Report progress.
				tm.mu.Lock()
				cb := tm.progressCB
				tm.mu.Unlock()
				if cb != nil {
					var progress float64
					if currentFile.Size > 0 {
						progress = float64(pt.bytesSent) / float64(currentFile.Size)
					} else {
						progress = 1.0
					}
					cb(pt.fileIndex, pt.fileTotal, currentFile.Name, progress, pt.bytesSent, currentFile.Size)
				}
			}

			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				tm.logger.Error("failed to read file", "error", readErr)
				return
			}
		}

		// Send completion.
		if err := tm.client.SendFileTransferComplete(); err != nil {
			tm.logger.Error("failed to send complete", "error", err)
			return
		}

		tm.mu.Lock()
		pt.fileIndex++
		pt.currentFile = nil
		pt.currentPath = ""
		hasMore := len(pt.pendingFiles) > 0
		tm.mu.Unlock()

		if hasMore {
			if err := tm.SendNextFile(peerID); err != nil {
				tm.logger.Error("failed to send next file", "error", err)
			}
		} else {
			tm.mu.Lock()
			tm.cancelFn = nil
			delete(tm.peers, peerID)
			tm.mu.Unlock()
			_ = tm.client.SendMessageTransferComplete()
		}
	}()

	return nil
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
	dest = uniquePath(dest)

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
		if pr.total > 0 {
			progress = float64(pr.done+pr.bytes) / float64(pr.total)
		} else if pr.header.Size > 0 {
			progress = float64(pr.bytes) / float64(pr.header.Size)
		}
		count := pr.count
		if count == 0 {
			count = 1
		}
		tm.progressCB(pr.index, count, pr.header.Name, progress, pr.bytes, pr.header.Size)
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
func uniquePath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 1; i < 10000; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return path
}

// detectMIME detects the MIME type of a file based on its extension.
func detectMIME(path string, info os.FileInfo) string {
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
	}
}
