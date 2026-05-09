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
	"golang.org/x/crypto/sha3"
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
	return c.WebURL + "/project/?pairKey=" + pairKey
}

// RoomURL returns the full URL for a public room code, suitable for QR codes.
// Returns empty string if WebURL is not configured.
func (c ServerConfig) RoomURL(roomCode string) string {
	if c.WebURL == "" {
		return ""
	}
	return c.WebURL + "/project/?publicRoomId=" + roomCode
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
	SendProgress(progress float64) error
	SendFileTransferComplete() error
	SendMessageTransferComplete() error
	SendText(text string) error
	SendWSChunk(to, roomType, roomID, chunk string) error
}

// Client is a PairDrop WebSocket client.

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
	c.peerID = uuid.New().String()
	c.peerHash = computePeerIDHash(c.peerID)

	serverURL, err := url.Parse(c.config.URL)
	if err != nil {
		return fmt.Errorf("parse server URL: %w", err)
	}
	params := serverURL.Query()
	params.Set("webrtc_supported", "true")
	params.Set("peer_id", c.peerID)
	params.Set("peer_id_hash", c.peerHash)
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

// PeerID returns the client's generated peer ID.
func (c *Client) PeerID() string {
	return c.peerID
}

// PeerIDHash returns the computed peer ID hash.
func (c *Client) PeerIDHash() string {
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

// SendText sends a text message to a peer.
func (c *Client) SendText(text string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	return c.Send(Text{
		Type: MessageText,
		Text: encoded,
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
			select {
			case c.events.Error <- fmt.Errorf("read: %w", err):
			default:
			}
			return
		}

		if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
			select {
			case c.events.Error <- fmt.Errorf("unexpected close: %w", err):
			default:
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

func (c *Client) dispatch(msg any) {
	switch m := msg.(type) {
	case *Ping:
		if err := c.Send(Pong{Type: MessagePong}); err != nil {
			c.logger.Warn("failed to send pong", "error", err)
		}
		return
	case *WSConfig:
		select {
		case c.events.WSConfig <- *m:
		default:
		}
	case *DisplayName:
		select {
		case c.events.DisplayName <- *m:
		default:
		}
	case *PeerJoined:
		select {
		case c.events.PeerJoined <- *m:
		default:
		}
	case *Peers:
		select {
		case c.events.Peers <- *m:
		default:
		}
	case *PeerLeft:
		select {
		case c.events.PeerLeft <- *m:
		default:
		}
	case *PairDeviceInitiated:
		select {
		case c.events.PairDeviceInitiated <- *m:
		default:
		}
	case *PairDeviceJoined:
		select {
		case c.events.PairDeviceJoined <- *m:
		default:
		}
	case *PairDeviceCanceled:
		select {
		case c.events.PairDeviceCanceled <- *m:
		default:
		}
	case *PublicRoomCreated:
		select {
		case c.events.PublicRoomCreated <- *m:
		default:
		}
	case *PublicRoomLeft:
		select {
		case c.events.PublicRoomLeft <- *m:
		default:
		}
	case *PublicRoomIDInvalid:
		select {
		case c.events.PublicRoomIDInvalid <- *m:
		default:
		}
	case *PairDeviceJoinKeyInvalid:
		select {
		case c.events.PairDeviceJoinKeyInvalid <- *m:
		default:
		}
	case *JoinKeyRateLimit:
		select {
		case c.events.JoinKeyRateLimit <- *m:
		default:
		}
	case *SecretRoomDeleted:
		select {
		case c.events.SecretRoomDeleted <- *m:
		default:
		}
	case *RoomSecretRegenerated:
		select {
		case c.events.RoomSecretRegenerated <- *m:
		default:
		}
	case *Signal:
		select {
		case c.events.Signal <- *m:
		default:
		}
	case *Request:
		select {
		case c.events.Request <- *m:
		default:
		}
	case *Progress:
		select {
		case c.events.Progress <- *m:
		default:
		}
	case *FileTransferComplete:
		select {
		case c.events.FileTransferComplete <- *m:
		default:
		}
	case *MessageTransferComplete:
		select {
		case c.events.MessageTransferComplete <- *m:
		default:
		}
	case *FileHeader:
		select {
		case c.events.FileHeader <- *m:
		default:
		}
	case *PartitionReceived:
		select {
		case c.events.PartitionReceived <- *m:
		default:
		}
	case *FilesTransferResponse:
		select {
		case c.events.FilesTransferResponse <- *m:
		default:
		}
	case *Text:
		select {
		case c.events.Text <- *m:
		default:
		}
	case *DisplayNameChanged:
		select {
		case c.events.DisplayNameChanged <- *m:
		default:
		}
	}
}

func computePeerIDHash(peerID string) string {
	const serverSecret = "pairdrop-server-secret"

	peerHash := sha3.New512()
	peerHash.Write([]byte(peerID))
	peerHashDigest := peerHash.Sum(nil)

	serverHash := sha3.New512()
	serverHash.Write([]byte(serverSecret))
	serverHash.Write(peerHashDigest)
	return fmt.Sprintf("%x", serverHash.Sum(nil))
}

// DefaultEventsFunc returns a default ClientEvents configuration.
func DefaultEventsFunc() ClientEvents {
	return defaultEvents()
}
