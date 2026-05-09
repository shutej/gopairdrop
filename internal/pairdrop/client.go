package pairdrop

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"runtime"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// ServerConfig holds the configuration for connecting to a PairDrop server.
type ServerConfig struct {
	// URL is the WebSocket endpoint (e.g. "wss://pairdrop.net/server").
	URL string
	// WebURL is the base URL of the web UI, used for pairing QR codes
	// (e.g. "https://pairdrop.net"). If empty, pairing QR codes are disabled.
	WebURL string
}

// PairingURL returns the full URL for a pairing code, suitable for QR codes.
// Returns empty string if WebURL is not configured.
func (c ServerConfig) PairingURL(pairKey string) string {
	if c.WebURL == "" {
		return ""
	}
	return c.WebURL + "/?pairKey=" + url.QueryEscape(pairKey)
}

// RoomURL returns the full URL for a public room code, suitable for QR codes.
// Returns empty string if WebURL is not configured.
func (c ServerConfig) RoomURL(roomCode string) string {
	if c.WebURL == "" {
		return ""
	}
	return c.WebURL + "/?publicRoomId=" + url.QueryEscape(roomCode)
}

// DefaultServer is the public PairDrop instance.
var DefaultServer = ServerConfig{
	URL:    "wss://pairdrop.net/server",
	WebURL: "https://pairdrop.net",
}

// ClientEvents holds the callback channels for incoming messages.
type ClientEvents struct {
	WSConfig                 chan WSConfig
	DisplayName              chan DisplayName
	PeerJoined               chan PeerJoined
	Peers                    chan Peers
	PeerLeft                 chan PeerLeft
	PairDeviceInitiated      chan PairDeviceInitiated
	PairDeviceJoined         chan PairDeviceJoined
	PairDeviceCanceled       chan PairDeviceCanceled
	PublicRoomCreated        chan PublicRoomCreated
	PublicRoomLeft           chan PublicRoomLeft
	PublicRoomIDInvalid      chan PublicRoomIDInvalid
	PairDeviceJoinKeyInvalid chan PairDeviceJoinKeyInvalid
	JoinKeyRateLimit         chan JoinKeyRateLimit
	SecretRoomDeleted        chan SecretRoomDeleted
	RoomSecretRegenerated    chan RoomSecretRegenerated
	Signal                   chan Signal
	Request                  chan Request
	Progress                 chan Progress
	FileTransferComplete     chan FileTransferComplete
	MessageTransferComplete  chan MessageTransferComplete
	FileHeader               chan FileHeader
	PartitionReceived        chan PartitionReceived
	FilesTransferResponse    chan FilesTransferResponse
	Text                     chan Text
	DisplayNameChanged       chan DisplayNameChanged
	Error                    chan error
	Close                    chan struct{}
}

func makeCh[T any]() chan T {
	return make(chan T, 64)
}

func defaultEvents() ClientEvents {
	return ClientEvents{
		WSConfig:                 makeCh[WSConfig](),
		DisplayName:              makeCh[DisplayName](),
		PeerJoined:               makeCh[PeerJoined](),
		Peers:                    makeCh[Peers](),
		PeerLeft:                 makeCh[PeerLeft](),
		PairDeviceInitiated:      makeCh[PairDeviceInitiated](),
		PairDeviceJoined:         makeCh[PairDeviceJoined](),
		PairDeviceCanceled:       makeCh[PairDeviceCanceled](),
		PublicRoomCreated:        makeCh[PublicRoomCreated](),
		PublicRoomLeft:           makeCh[PublicRoomLeft](),
		PublicRoomIDInvalid:      makeCh[PublicRoomIDInvalid](),
		PairDeviceJoinKeyInvalid: makeCh[PairDeviceJoinKeyInvalid](),
		JoinKeyRateLimit:         makeCh[JoinKeyRateLimit](),
		SecretRoomDeleted:        makeCh[SecretRoomDeleted](),
		RoomSecretRegenerated:    makeCh[RoomSecretRegenerated](),
		Signal:                   makeCh[Signal](),
		Request:                  makeCh[Request](),
		Progress:                 makeCh[Progress](),
		FileTransferComplete:     makeCh[FileTransferComplete](),
		MessageTransferComplete:  makeCh[MessageTransferComplete](),
		FileHeader:               makeCh[FileHeader](),
		PartitionReceived:        makeCh[PartitionReceived](),
		FilesTransferResponse:    makeCh[FilesTransferResponse](),
		Text:                     makeCh[Text](),
		DisplayNameChanged:       makeCh[DisplayNameChanged](),
		Error:                    makeCh[error](),
		Close:                    makeCh[struct{}](),
	}
}

// TransferClient is the subset of Client methods used by TransferManager.
type TransferClient interface {
	SendRequest(header []FileHeaderItem, totalSize int64, thumbnailDataURL string) error
	SendFilesTransferResponse(accepted bool, reason string) error
	SendFileHeader(name string, mime string, size int64) error
	SendPartition(offset int64) error
	SendPartitionReceived(offset int64) error
	SendProgress(progress float64) error
	SendFileTransferComplete() error
	SendMessageTransferComplete() error
	SendText(to, roomType, roomID, text string) error
	SendWSChunk(to, roomType, roomID, chunk string) error
}

// Client is a PairDrop WebSocket client.
type Client struct {
	conn     *websocket.Conn
	events   ClientEvents
	config   ServerConfig
	peerID   string
	peerHash string
	logger   *slog.Logger
	ctx      context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	closed   bool
	loopWg   sync.WaitGroup // tracks the readLoop goroutine
}

// NewClient creates a new PairDrop client.
func NewClient(config ServerConfig, events ClientEvents, logger *slog.Logger) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		config: config,
		events: events,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Connect establishes the WebSocket connection to the PairDrop server.
func (c *Client) Connect() error {
	c.mu.Lock()
	c.peerID = uuid.New().String()
	peerID := c.peerID
	c.mu.Unlock()

	serverURL, err := url.Parse(c.config.URL)
	if err != nil {
		return fmt.Errorf("parse server URL: %w", err)
	}
	params := serverURL.Query()
	params.Set("webrtc_supported", "true")
	params.Set("peer_id", peerID)
	serverURL.RawQuery = params.Encode()

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	headers := http.Header{}
	headers.Set("User-Agent", userAgent())

	conn, _, err := dialer.Dial(serverURL.String(), headers)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}

	c.conn = conn
	c.logger.Info("connected to PairDrop server", "url", serverURL.String())

	c.loopWg.Add(1)
	go c.readLoop()

	return nil
}

// userAgent returns a User-Agent string that ua-parser-js on the PairDrop
// server can parse into a meaningful OS and browser name. Without this, the
// server produces the literal string "undefined" as the device name.
func userAgent() string {
	var platform string
	switch runtime.GOOS {
	case "darwin":
		platform = "Macintosh; Intel Mac OS X 10_15_7"
	case "windows":
		platform = "Windows NT 10.0; Win64; x64"
	default:
		platform = "X11; Linux " + runtime.GOARCH
	}
	return "Mozilla/5.0 (" + platform + ") gopairdrop/1.0"
}

// Close closes the WebSocket connection.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}
	c.closed = true
	c.cancel()

	return c.conn.Close()
}

// Reconnect resets the client's internal state and establishes a new WebSocket
// connection to the PairDrop server. It creates fresh event channels so that
// callers must call Events() again after a successful reconnect. It waits for
// the old readLoop goroutine to exit before proceeding.
func (c *Client) Reconnect() error {
	// Cancel the old context to signal readLoop to stop, then wait for it
	// to finish outside the lock to avoid holding the mutex while blocking.
	c.mu.Lock()
	c.cancel()
	c.mu.Unlock()

	c.loopWg.Wait()

	c.mu.Lock()
	c.closed = false
	c.ctx, c.cancel = context.WithCancel(context.Background())
	// Create fresh event channels so that the old (closed) Close channel
	// doesn't immediately terminate the new event loop.
	c.events = defaultEvents()
	c.mu.Unlock()

	return c.Connect()
}

// IsClosed reports whether the client was intentionally closed via Close().
func (c *Client) IsClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// PeerID returns the client's generated peer ID.
func (c *Client) PeerID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.peerID
}

// PeerIDHash returns the computed peer ID hash.
func (c *Client) PeerIDHash() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.peerHash
}

// Send sends a JSON message to the server.
func (c *Client) Send(msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return fmt.Errorf("connection closed")
	}

	return c.conn.WriteMessage(websocket.TextMessage, data)
}

// SendBinary sends a binary message to the server.
func (c *Client) SendBinary(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return fmt.Errorf("connection closed")
	}

	return c.conn.WriteMessage(websocket.BinaryMessage, data)
}

// JoinIPRoom joins the IP-based room for local network discovery.
func (c *Client) JoinIPRoom() error {
	return c.Send(map[string]string{"type": string(MessageJoinIPRoom)})
}

// CreatePublicRoom creates a new public room.
func (c *Client) CreatePublicRoom() error {
	return c.Send(map[string]string{"type": string(MessageCreatePublicRoom)})
}

// JoinPublicRoom joins an existing public room.
func (c *Client) JoinPublicRoom(roomID string) error {
	return c.Send(map[string]any{
		"type":            string(MessageJoinPublicRoom),
		"publicRoomId":    roomID,
		"createIfInvalid": false,
	})
}

// LeavePublicRoom leaves the current public room.
func (c *Client) LeavePublicRoom() error {
	return c.Send(map[string]string{"type": string(MessageLeavePublicRoom)})
}

// SendRoomSecrets sends stored room secrets to the server to join secret rooms.
func (c *Client) SendRoomSecrets(secrets []string) error {
	if len(secrets) == 0 {
		return nil
	}
	return c.Send(RoomSecrets{
		Type:        MessageRoomSecrets,
		RoomSecrets: secrets,
	})
}

// SendRoomSecretsDeleted tells the server to forget the given room secrets.
func (c *Client) SendRoomSecretsDeleted(secrets []string) error {
	if len(secrets) == 0 {
		return nil
	}
	return c.Send(RoomSecretsDeleted{
		Type:        MessageRoomSecretsDeleted,
		RoomSecrets: secrets,
	})
}

// PairDeviceInitiate starts the device pairing flow.
func (c *Client) PairDeviceInitiate() error {
	return c.Send(map[string]string{"type": string(MessagePairDeviceInitiate)})
}

// PairDeviceJoin sends a pairing code to join.
func (c *Client) PairDeviceJoin(pairKey string) error {
	return c.Send(map[string]any{
		"type":    string(MessagePairDeviceJoin),
		"pairKey": pairKey,
	})
}

// PairDeviceCancel cancels the pairing flow.
func (c *Client) PairDeviceCancel(pairKey string) error {
	return c.Send(map[string]any{
		"type":    string(MessagePairDeviceCancel),
		"pairKey": pairKey,
	})
}

// SendSignal sends a WebRTC signaling message via the WebSocket relay.
func (c *Client) SendSignal(to, roomType, roomID string, sdp *SessionDescription, ice *ICECandidate) error {
	return c.Send(Signal{
		Type:     MessageSignal,
		To:       to,
		RoomType: roomType,
		RoomID:   roomID,
		SDP:      sdp,
		ICE:      ice,
	})
}

// SendRequest initiates a file transfer request.
func (c *Client) SendRequest(header []FileHeaderItem, totalSize int64, thumbnailDataURL string) error {
	return c.Send(Request{
		Type:             MessageRequest,
		Header:           header,
		TotalSize:        totalSize,
		ImagesOnly:       false,
		ThumbnailDataURL: thumbnailDataURL,
	})
}

// SendFilesTransferResponse responds to a file transfer request.
func (c *Client) SendFilesTransferResponse(accepted bool, reason string) error {
	return c.Send(FilesTransferResponse{
		Type:     MessageFilesTransferResponse,
		Accepted: accepted,
		Reason:   reason,
	})
}

// SendFileHeader sends a file header before streaming chunks.
func (c *Client) SendFileHeader(name string, mime string, size int64) error {
	return c.Send(FileHeader{
		Type: MessageHeader,
		Size: size,
		Name: name,
		MIME: mime,
	})
}

// SendPartition signals a partition boundary.
func (c *Client) SendPartition(offset int64) error {
	return c.Send(Partition{
		Type:   MessagePartition,
		Offset: offset,
	})
}

// SendPartitionReceived acknowledges a partition boundary.
func (c *Client) SendPartitionReceived(offset int64) error {
	return c.Send(PartitionReceived{
		Type:   MessagePartitionReceived,
		Offset: offset,
	})
}

// SendProgress reports transfer progress.
func (c *Client) SendProgress(progress float64) error {
	return c.Send(Progress{
		Type:     MessageProgress,
		Progress: progress,
	})
}

// SendFileTransferComplete signals file transfer completion.
func (c *Client) SendFileTransferComplete() error {
	return c.Send(FileTransferComplete{Type: MessageFileTransferComplete})
}

// SendMessageTransferComplete signals all messages are done.
func (c *Client) SendMessageTransferComplete() error {
	return c.Send(MessageTransferComplete{Type: MessageMessageTransferComplete})
}

// SendText sends a text message to a specific peer.
func (c *Client) SendText(to, roomType, roomID, text string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	return c.Send(Text{
		Type:     MessageText,
		To:       to,
		RoomType: roomType,
		RoomID:   roomID,
		Text:     encoded,
	})
}

// SendDisplayNameChanged sends a display name change to the server.
func (c *Client) SendDisplayNameChanged(displayName string) error {
	return c.Send(DisplayNameChanged{
		Type:        MessageDisplayNameChanged,
		DisplayName: displayName,
	})
}

// SendWSChunk sends a base64-encoded chunk over WebSocket fallback.
func (c *Client) SendWSChunk(to, roomType, roomID, chunk string) error {
	return c.Send(WSChunk{
		Type:     MessageWSChunk,
		To:       to,
		RoomType: roomType,
		RoomID:   roomID,
		Chunk:    chunk,
	})
}

// Events returns the event channels.
func (c *Client) Events() ClientEvents {
	return c.events
}

func (c *Client) readLoop() {
	defer c.loopWg.Done()
	defer close(c.events.Close)

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
		}

		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if c.ctx.Err() != nil {
				return
			}
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				wrappedErr := fmt.Errorf("unexpected close: %w", err)
				select {
				case c.events.Error <- wrappedErr:
				default:
					c.logger.Error("error event dropped: channel full", "error", wrappedErr)
				}
				return
			}
			readErr := fmt.Errorf("read: %w", err)
			select {
			case c.events.Error <- readErr:
			default:
				c.logger.Error("error event dropped: channel full", "error", readErr)
			}
			return
		}

		msg, err := ParseMessage(message)
		if err != nil {
			c.logger.Warn("failed to parse message", "error", err)
			continue
		}
		if msg == nil {
			continue
		}

		c.dispatch(msg)
	}
}

// dispatchCritical sends a value on a channel, blocking until delivered or the
// client's context is cancelled. It logs an error if the event cannot be
// delivered because the context was cancelled (i.e. the client is shutting
// down). Critical events are those whose loss would cause silent protocol
// failures (signaling, transfer handshake, peer tracking).
func dispatchCritical[T any](c *Client, ch chan T, val T, msgType string) {
	select {
	case ch <- val:
	case <-c.ctx.Done():
		c.logger.Error("critical event dropped: client shutting down", "type", msgType)
	}
}

// dispatchNonCritical sends a value on a channel without blocking. If the
// channel buffer is full the event is dropped and a warning is logged.
// Non-critical events are those where occasional loss is acceptable (e.g.
// progress updates).
func dispatchNonCritical[T any](c *Client, ch chan T, val T, msgType string) {
	select {
	case ch <- val:
	default:
		c.logger.Warn("event dropped: channel full", "type", msgType)
	}
}

func (c *Client) dispatch(msg any) {
	switch m := msg.(type) {
	case *Ping:
		if err := c.Send(Pong{Type: MessagePong}); err != nil {
			c.logger.Warn("failed to send pong", "error", err)
		}
		return

	// --- Critical: identity & peer tracking ---
	case *DisplayName:
		// The server is the authority for the peer ID and its hash. The hash
		// is computed using a per-instance random secret that is never shared
		// with clients, so we must accept whatever the server tells us.
		if m.PeerIDHash != "" || m.PeerID != "" {
			c.mu.Lock()
			if m.PeerIDHash != "" {
				c.peerHash = m.PeerIDHash
			}
			if m.PeerID != "" {
				c.peerID = m.PeerID
			}
			c.mu.Unlock()
		}
		dispatchCritical(c, c.events.DisplayName, *m, string(MessageDisplayName))
	case *PeerJoined:
		dispatchCritical(c, c.events.PeerJoined, *m, string(MessagePeerJoined))
	case *Peers:
		dispatchCritical(c, c.events.Peers, *m, string(MessagePeers))
	case *PeerLeft:
		dispatchCritical(c, c.events.PeerLeft, *m, string(MessagePeerLeft))

	// --- Critical: WebRTC signaling ---
	case *Signal:
		dispatchCritical(c, c.events.Signal, *m, string(MessageSignal))

	// --- Critical: file transfer protocol ---
	case *Request:
		dispatchCritical(c, c.events.Request, *m, string(MessageRequest))
	case *FilesTransferResponse:
		dispatchCritical(c, c.events.FilesTransferResponse, *m, string(MessageFilesTransferResponse))
	case *FileHeader:
		dispatchCritical(c, c.events.FileHeader, *m, string(MessageHeader))
	case *PartitionReceived:
		dispatchCritical(c, c.events.PartitionReceived, *m, string(MessagePartitionReceived))
	case *FileTransferComplete:
		dispatchCritical(c, c.events.FileTransferComplete, *m, string(MessageFileTransferComplete))
	case *MessageTransferComplete:
		dispatchCritical(c, c.events.MessageTransferComplete, *m, string(MessageMessageTransferComplete))

	// --- Critical: pairing flow ---
	case *PairDeviceInitiated:
		dispatchCritical(c, c.events.PairDeviceInitiated, *m, string(MessagePairDeviceInitiated))
	case *PairDeviceJoined:
		dispatchCritical(c, c.events.PairDeviceJoined, *m, string(MessagePairDeviceJoined))
	case *PairDeviceCanceled:
		dispatchCritical(c, c.events.PairDeviceCanceled, *m, string(MessagePairDeviceCanceled))
	case *WSConfig:
		dispatchCritical(c, c.events.WSConfig, *m, string(MessageWSConfig))
	case *SecretRoomDeleted:
		dispatchCritical(c, c.events.SecretRoomDeleted, *m, string(MessageSecretRoomDeleted))
	case *RoomSecretRegenerated:
		dispatchCritical(c, c.events.RoomSecretRegenerated, *m, string(MessageRoomSecretRegenerated))

	// --- Non-critical: room management notifications ---
	case *PublicRoomCreated:
		dispatchNonCritical(c, c.events.PublicRoomCreated, *m, string(MessagePublicRoomCreated))
	case *PublicRoomLeft:
		dispatchNonCritical(c, c.events.PublicRoomLeft, *m, string(MessagePublicRoomLeft))
	case *PublicRoomIDInvalid:
		dispatchNonCritical(c, c.events.PublicRoomIDInvalid, *m, string(MessagePublicRoomIDInvalid))
	case *PairDeviceJoinKeyInvalid:
		dispatchNonCritical(c, c.events.PairDeviceJoinKeyInvalid, *m, string(MessagePairDeviceJoinKeyInvalid))
	case *JoinKeyRateLimit:
		dispatchNonCritical(c, c.events.JoinKeyRateLimit, *m, string(MessageJoinKeyRateLimit))

	// --- Non-critical: progress & cosmetic updates ---
	case *Progress:
		dispatchNonCritical(c, c.events.Progress, *m, string(MessageProgress))
	case *Text:
		dispatchNonCritical(c, c.events.Text, *m, string(MessageText))
	case *DisplayNameChanged:
		dispatchNonCritical(c, c.events.DisplayNameChanged, *m, string(MessageDisplayNameChanged))
	}
}

// DefaultEventsFunc returns a default ClientEvents configuration.
func DefaultEventsFunc() ClientEvents {
	return defaultEvents()
}
