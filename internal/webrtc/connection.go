// Package webrtc wraps pion/webrtc for PairDrop file transfers.
package webrtc

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
)

// ICEServer holds STUN/TURN server configuration.
type ICEServer struct {
	URL        string `json:"url"`
	Username   string `json:"username,omitempty"`
	Credential string `json:"credential,omitempty"`
}

// Config holds the WebRTC configuration from the server's ws-config.
type Config struct {
	RTCServers []ICEServer
}

// DataChannelHandler is called when data arrives on a channel.
// isString is true when the message was sent as a text frame (JSON control
// messages), false for binary frames (file chunks). This mirrors the
// WebRTC SCTP text-vs-binary distinction that the reference PairDrop
// JavaScript client relies on via typeof.
type DataChannelHandler func(data []byte, isString bool)

// DataChannelOpenHandler is called when a data channel opens.
type DataChannelOpenHandler func()

// DataChannelCloseHandler is called when a channel closes.
type DataChannelCloseHandler func()

// ICECandidateHandler is called when an ICE candidate is gathered.
type ICECandidateHandler func(candidate string, mid string, mLineIndex uint16)

// Connection wraps a pion/webrtc PeerConnection for PairDrop use.
type Connection struct {
	pc           *webrtc.PeerConnection
	dc           *webrtc.DataChannel
	handler      DataChannelHandler
	openHandler  DataChannelOpenHandler
	closeHandler DataChannelCloseHandler
	iceHandler   ICECandidateHandler
	mu           sync.RWMutex
	logger       *slog.Logger
	ctx          context.Context
	cancel       context.CancelFunc
}

// NewConnection creates a new WebRTC connection with the given config.
func NewConnection(cfg Config, logger *slog.Logger) *Connection {
	ctx, cancel := context.WithCancel(context.Background())

	iceServers := make([]webrtc.ICEServer, 0, len(cfg.RTCServers))
	for _, s := range cfg.RTCServers {
		iceServers = append(iceServers, webrtc.ICEServer{
			URLs:       []string{s.URL},
			Username:   s.Username,
			Credential: s.Credential,
		})
	}

	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{
		ICEServers: iceServers,
	})
	if err != nil {
		logger.Error("failed to create peer connection", "error", err)
		cancel()
		return nil
	}

	c := &Connection{
		pc:     pc,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}

	c.pc.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate == nil || candidate.ToJSON() == (webrtc.ICECandidateInit{}) {
			return
		}
		init := candidate.ToJSON()
		c.mu.RLock()
		h := c.iceHandler
		c.mu.RUnlock()
		if h != nil {
			h(init.Candidate, pointerValue(init.SDPMid), pointerValue(init.SDPMLineIndex))
		}
	})

	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		logger.Info("data channel opened", "label", dc.Label())
		c.mu.Lock()
		c.dc = dc
		c.mu.Unlock()

		dc.OnOpen(func() {
			logger.Info("data channel is open")
			c.mu.RLock()
			h := c.openHandler
			c.mu.RUnlock()
			if h != nil {
				h()
			}
		})

		dc.OnMessage(func(msg webrtc.DataChannelMessage) {
			c.mu.RLock()
			h := c.handler
			c.mu.RUnlock()
			if h == nil {
				return
			}
			if msg.IsString {
				h([]byte(msg.Data), true)
			} else {
				h(msg.Data, false)
			}
		})

		dc.OnClose(func() {
			logger.Info("data channel closed")
			c.mu.RLock()
			h := c.closeHandler
			c.mu.RUnlock()
			if h != nil {
				h()
			}
		})
	})

	return c
}

// SetHandler sets the callback for incoming data channel messages.
func (c *Connection) SetHandler(h DataChannelHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handler = h
}

// SetOpenHandler sets the callback for data channel open.
func (c *Connection) SetOpenHandler(h DataChannelOpenHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.openHandler = h
}

// SetCloseHandler sets the callback for data channel close.
func (c *Connection) SetCloseHandler(h DataChannelCloseHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeHandler = h
}

// SetICECandidateHandler sets the callback for ICE candidate gathering.
func (c *Connection) SetICECandidateHandler(h ICECandidateHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.iceHandler = h
}

// CreateOffer generates an SDP offer.
func (c *Connection) CreateOffer() (string, error) {
	offer, err := c.pc.CreateOffer(nil)
	if err != nil {
		return "", fmt.Errorf("create offer: %w", err)
	}

	if err := c.pc.SetLocalDescription(offer); err != nil {
		return "", fmt.Errorf("set local description: %w", err)
	}

	return offer.SDP, nil
}

// SetRemoteDescription sets the remote SDP (answer or offer).
func (c *Connection) SetRemoteDescription(sdp string, sdpType string) error {
	var stype webrtc.SDPType
	switch sdpType {
	case "offer":
		stype = webrtc.SDPTypeOffer
	case "answer":
		stype = webrtc.SDPTypeAnswer
	default:
		return fmt.Errorf("unknown SDP type: %s", sdpType)
	}

	desc := webrtc.SessionDescription{
		Type: stype,
		SDP:  sdp,
	}

	return c.pc.SetRemoteDescription(desc)
}

// CreateAnswer generates an SDP answer.
func (c *Connection) CreateAnswer() (string, error) {
	answer, err := c.pc.CreateAnswer(nil)
	if err != nil {
		return "", fmt.Errorf("create answer: %w", err)
	}

	if err := c.pc.SetLocalDescription(answer); err != nil {
		return "", fmt.Errorf("set local description: %w", err)
	}

	return answer.SDP, nil
}

// AddICECandidate adds a remote ICE candidate.
func (c *Connection) AddICECandidate(candidate string, mid string, mLineIndex uint16) error {
	cand := webrtc.ICECandidateInit{
		Candidate:     candidate,
		SDPMid:        &mid,
		SDPMLineIndex: &mLineIndex,
	}
	return c.pc.AddICECandidate(cand)
}

// CreateDataChannel creates an ordered data channel for file transfer.
func (c *Connection) CreateDataChannel(label string) error {
	dc, err := c.pc.CreateDataChannel(label, &webrtc.DataChannelInit{
		Ordered: boolPtr(true),
	})
	if err != nil {
		return fmt.Errorf("create data channel: %w", err)
	}

	c.mu.Lock()
	c.dc = dc
	c.mu.Unlock()

	dc.OnOpen(func() {
		c.logger.Info("data channel opened", "label", label)
		c.mu.RLock()
		h := c.openHandler
		c.mu.RUnlock()
		if h != nil {
			h()
		}
	})

	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		c.mu.RLock()
		h := c.handler
		c.mu.RUnlock()
		if h == nil {
			return
		}
		if msg.IsString {
			h([]byte(msg.Data), true)
		} else {
			h(msg.Data, false)
		}
	})

	dc.OnClose(func() {
		c.logger.Info("data channel closed", "label", label)
		c.mu.RLock()
		h := c.closeHandler
		c.mu.RUnlock()
		if h != nil {
			h()
		}
	})

	return nil
}

// Send sends binary data over the data channel.
func (c *Connection) Send(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.dc == nil || c.dc.ReadyState() != webrtc.DataChannelStateOpen {
		return fmt.Errorf("data channel not open")
	}

	return c.dc.Send(data)
}

// SendText sends a text message over the data channel.
func (c *Connection) SendText(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.dc == nil || c.dc.ReadyState() != webrtc.DataChannelStateOpen {
		return fmt.Errorf("data channel not open")
	}

	return c.dc.SendText(text)
}

// SendBase64 sends a base64-encoded string over the data channel.
func (c *Connection) SendBase64(encoded string) error {
	return c.SendText(encoded)
}

// Close closes the connection.
func (c *Connection) Close() error {
	c.cancel()
	return c.pc.Close()
}

// WaitUntilConnected blocks until the peer connection is connected or context is cancelled.
func (c *Connection) WaitUntilConnected(ctx context.Context) error {
	done := make(chan struct{})
	var once sync.Once

	// Register the callback BEFORE checking current state to avoid TOCTOU race.
	// If the state transitions between registering and checking, the callback
	// will fire and we won't miss it.
	c.pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		if state == webrtc.PeerConnectionStateConnected {
			once.Do(func() { close(done) })
		}
	})

	// Now check if already connected. If the transition happened before or
	// during callback registration, this catches it.
	if c.pc.ConnectionState() == webrtc.PeerConnectionStateConnected {
		once.Do(func() { close(done) })
	}

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(30 * time.Second):
		return fmt.Errorf("timed out waiting for connection")
	}
}

func boolPtr(b bool) *bool {
	return &b
}

func pointerValue[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
