// Package transfer handles file and text transfers over WebRTC data channels.
package transfer

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
	"github.com/gopairdrop/gopairdrop/internal/webrtc"
)

const (
	chunkSize    = 64 * 1024 // 64KB chunks
	partitionSize = 1 * 1024 * 1024 // 1MB partitions
)

// ProgressCallback is called with progress updates (0.0 to 1.0).
type ProgressCallback func(fileIndex, fileTotal int, fileName string, progress float64)

// TransferManager handles file and text transfers.
type TransferManager struct {
	conn       *webrtc.Connection
	client     pairdrop.TransferClient
	logger     *slog.Logger
	handler    *MessageHandler
	progressCB ProgressCallback
	mu         sync.Mutex
	peers      map[string]*PeerTransfer
}

// PeerTransfer tracks the state of a transfer with a specific peer.
type PeerTransfer struct {
	pendingFiles []pairdrop.FileHeaderItem
	currentFile  *pairdrop.FileHeaderItem
	bytesSent    int64
	bytesTotal   int64
	fileIndex    int
	fileTotal    int
}

// NewTransferManager creates a new transfer manager.
func NewTransferManager(conn *webrtc.Connection, client pairdrop.TransferClient, logger *slog.Logger) *TransferManager {
	tm := &TransferManager{
		conn:    conn,
		client:  client,
		logger:  logger,
		peers:   make(map[string]*PeerTransfer),
	}

	tm.handler = NewMessageHandler(tm, logger)
	conn.SetHandler(tm.handler.HandleMessage)

	return tm
}

// SetProgressCallback sets the progress callback.
func (tm *TransferManager) SetProgressCallback(cb ProgressCallback) {
	tm.progressCB = cb
}

// SendFiles initiates a file transfer to the given peer.
func (tm *TransferManager) SendFiles(peerID string, filePaths []string) error {
	files := make([]pairdrop.FileHeaderItem, 0, len(filePaths))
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
		totalSize += info.Size()
	}

	tm.mu.Lock()
	tm.peers[peerID] = &PeerTransfer{
		pendingFiles: files,
		bytesTotal:   totalSize,
		fileTotal:    len(files),
		fileIndex:    0,
	}
	tm.mu.Unlock()

	// Send transfer request.
	if err := tm.client.SendRequest(files, totalSize, ""); err != nil {
		return fmt.Errorf("send request: %w", err)
	}

	tm.logger.Info("file transfer request sent", "peer", peerID, "files", len(files))
	return nil
}

// SendText sends a text message to a peer.
func (tm *TransferManager) SendText(peerID string, text string) error {
	return tm.client.SendText(text)
}

// AcceptTransfer accepts an incoming file transfer from the given peer.
func (tm *TransferManager) AcceptTransfer(peerID string) error {
	return tm.client.SendFilesTransferResponse(true, "")
}

// RejectTransfer rejects an incoming file transfer.
func (tm *TransferManager) RejectTransfer(peerID string, reason string) error {
	return tm.client.SendFilesTransferResponse(false, reason)
}

// SendNextFile sends the next file in the queue.
func (tm *TransferManager) SendNextFile(peerID string) error {
	tm.mu.Lock()
	pt, ok := tm.peers[peerID]
	if !ok || len(pt.pendingFiles) == 0 {
		tm.mu.Unlock()
		return nil
	}

	currentFile := pt.pendingFiles[0]
	pt.pendingFiles = pt.pendingFiles[1:]
	pt.currentFile = &currentFile
	pt.bytesSent = 0
	tm.mu.Unlock()

	// Send file header.
	if err := tm.client.SendFileHeader(currentFile.Name, currentFile.MIME, currentFile.Size); err != nil {
		return fmt.Errorf("send header: %w", err)
	}

	// Open and read file.
	f, err := os.Open(filepath.Clean(currentFile.Name))
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer func() { _ = f.Close() }()

	// Stream file chunks.
	go func() {
		defer func() { _ = f.Close() }()
		buf := make([]byte, chunkSize)
		partitionOffset := int64(0)

		for {
			n, err := f.Read(buf)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buf[:n])

				if err := tm.conn.Send(data); err != nil {
					tm.logger.Error("failed to send chunk", "error", err)
					return
				}

				tm.mu.Lock()
				pt.bytesSent += int64(n)
				tm.mu.Unlock()

				partitionOffset += int64(n)

				// Send partition ACK at every 1MB.
				if partitionOffset >= partitionSize {
					if err := tm.client.SendPartition(pt.bytesSent); err != nil {
						tm.logger.Error("failed to send partition", "error", err)
						return
					}
					partitionOffset = 0
				}

				// Report progress.
				if tm.progressCB != nil {
					progress := float64(pt.bytesSent) / float64(currentFile.Size)
					tm.progressCB(pt.fileIndex, pt.fileTotal, currentFile.Name, progress)
				}
			}

			if err == io.EOF {
				break
			}
			if err != nil {
				tm.logger.Error("failed to read file", "error", err)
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
		tm.mu.Unlock()

		// Send next file if there are more.
		tm.mu.Lock()
		hasMore := len(pt.pendingFiles) > 0
		tm.mu.Unlock()

		if hasMore {
			if err := tm.SendNextFile(peerID); err != nil {
				tm.logger.Error("failed to send next file", "error", err)
			}
		} else {
			_ = tm.client.SendMessageTransferComplete()
		}
	}()

	return nil
}

// OnFileHeader is called when a file header is received.
func (tm *TransferManager) OnFileHeader(header pairdrop.FileHeader) {
	tm.logger.Info("received file header", "name", header.Name, "size", header.Size)
}

// OnFileComplete is called when a file transfer completes.
func (tm *TransferManager) OnFileComplete() {
	tm.logger.Info("file transfer complete")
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
	OnFileHeader(header pairdrop.FileHeader)
	OnFileComplete()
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
func (h *MessageHandler) HandleMessage(data []byte) {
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
		h.transfer.OnFileHeader(header)
	case string(pairdrop.MessageFileTransferComplete):
		h.transfer.OnFileComplete()
	}
}
