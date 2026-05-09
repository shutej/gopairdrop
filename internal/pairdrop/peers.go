package pairdrop

import (
	"log/slog"
	"sync"

	"github.com/gopairdrop/gopairdrop/internal/webrtc"
)

// SignalingClient is the subset of Client methods used by PeerManager to relay
// WebRTC signaling messages through the PairDrop WebSocket server.
type SignalingClient interface {
	SendSignal(to, roomType, roomID string, sdp *SessionDescription, ice *ICECandidate) error
}

// PeerConn tracks a WebRTC connection to a single peer.
type PeerConn struct {
	Conn     *webrtc.Connection
	PeerID   string
	RoomType string
	RoomID   string
}

// PeerCallbacks holds callback functions invoked by PeerManager on WebRTC
// events. All fields must be set before passing to NewPeerManager; they are
// treated as immutable once the PeerManager is created.
type PeerCallbacks struct {
	// OnDataReceived is called when data arrives on a peer's data channel.
	// isString is true for text-frame (JSON) messages, false for binary
	// (file chunk) messages, matching the WebRTC SCTP frame type.
	OnDataReceived func(peerID string, data []byte, isString bool)
	// OnPeerConnected is called when a peer's data channel opens.
	OnPeerConnected func(peerID string)
	// OnPeerDisconnected is called when a peer's connection closes.
	OnPeerDisconnected func(peerID string)
}

// PeerManager manages WebRTC connections to discovered peers.
type PeerManager struct {
	mu        sync.Mutex
	peers     map[string]*PeerConn
	client    SignalingClient
	rtcCfg    webrtc.Config
	logger    *slog.Logger
	callbacks PeerCallbacks // immutable after construction
}

// NewPeerManager creates a new PeerManager. The provided callbacks are stored
// immutably — they must not be modified after this call.
func NewPeerManager(client SignalingClient, logger *slog.Logger, callbacks PeerCallbacks) *PeerManager {
	return &PeerManager{
		peers:     make(map[string]*PeerConn),
		client:    client,
		logger:    logger,
		callbacks: callbacks,
	}
}

// SetRTCConfig updates the ICE server configuration used for new connections.
func (pm *PeerManager) SetRTCConfig(cfg webrtc.Config) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.rtcCfg = cfg
}

// ConnectToPeer creates a WebRTC connection and sends an SDP offer to a peer
// via the PairDrop signaling relay. This makes the CLI visible to browser peers.
func (pm *PeerManager) ConnectToPeer(peerID, roomType, roomID string) {
	pm.mu.Lock()
	if _, exists := pm.peers[peerID]; exists {
		pm.mu.Unlock()
		return
	}
	// Place a sentinel entry (Conn == nil) to prevent concurrent
	// ConnectToPeer/HandleSignal from creating a duplicate connection.
	pc := &PeerConn{
		PeerID:   peerID,
		RoomType: roomType,
		RoomID:   roomID,
	}
	pm.peers[peerID] = pc
	cfg := pm.rtcCfg
	pm.mu.Unlock()

	conn := webrtc.NewConnection(cfg, pm.logger)
	if conn == nil {
		pm.logger.Warn("failed to create WebRTC connection", "peer", peerID)
		pm.mu.Lock()
		delete(pm.peers, peerID)
		pm.mu.Unlock()
		return
	}

	pm.mu.Lock()
	pc.Conn = conn
	pm.mu.Unlock()

	pm.wireConnection(conn, peerID, roomType, roomID)

	// Create data channel and SDP offer.
	if err := conn.CreateDataChannel("data-channel"); err != nil {
		pm.logger.Warn("failed to create data channel", "peer", peerID, "error", err)
		conn.Close()
		pm.mu.Lock()
		delete(pm.peers, peerID)
		pm.mu.Unlock()
		return
	}

	sdp, err := conn.CreateOffer()
	if err != nil {
		pm.logger.Warn("failed to create offer", "peer", peerID, "error", err)
		conn.Close()
		pm.mu.Lock()
		delete(pm.peers, peerID)
		pm.mu.Unlock()
		return
	}

	// Send the SDP offer to the peer via the signaling server.
	if err := pm.client.SendSignal(peerID, roomType, roomID, &SessionDescription{
		Type: "offer",
		SDP:  sdp,
	}, nil); err != nil {
		pm.logger.Warn("failed to send signal", "peer", peerID, "error", err)
	}
}

// HandleSignal processes incoming WebRTC signals (SDP answers, ICE candidates).
func (pm *PeerManager) HandleSignal(sig Signal) {
	senderID := ""
	if sig.Sender != nil {
		senderID = sig.Sender.ID
	}
	if senderID == "" {
		return
	}

	var conn *webrtc.Connection

	pm.mu.Lock()
	pc, exists := pm.peers[senderID]
	if !exists {
		// Incoming signal from unknown peer — they are the caller.
		// Place a sentinel entry to prevent duplicate connections.
		roomType := sig.RoomType
		roomID := sig.RoomID
		pc = &PeerConn{
			PeerID:   senderID,
			RoomType: roomType,
			RoomID:   roomID,
		}
		pm.peers[senderID] = pc
		cfg := pm.rtcCfg
		pm.mu.Unlock()

		conn = webrtc.NewConnection(cfg, pm.logger)
		if conn == nil {
			pm.mu.Lock()
			delete(pm.peers, senderID)
			pm.mu.Unlock()
			return
		}

		pm.mu.Lock()
		pc.Conn = conn
		pm.mu.Unlock()

		pm.wireConnection(conn, senderID, roomType, roomID)
	} else {
		// Read Conn under the lock. If still nil, another goroutine is
		// setting up this peer — we cannot process the signal yet.
		conn = pc.Conn
		pm.mu.Unlock()
		if conn == nil {
			pm.logger.Warn("signal arrived for peer still connecting, ignoring", "peer", senderID)
			return
		}
	}

	// Process the signal using the local conn variable (safe without lock
	// since the pointer is never changed once set).
	if sig.SDP != nil {
		if err := conn.SetRemoteDescription(sig.SDP.SDP, sig.SDP.Type); err != nil {
			pm.logger.Warn("failed to set remote description", "peer", senderID, "error", err)
			return
		}

		if sig.SDP.Type == "offer" {
			// Create and send an answer.
			answer, err := conn.CreateAnswer()
			if err != nil {
				pm.logger.Warn("failed to create answer", "peer", senderID, "error", err)
				return
			}
			_ = pm.client.SendSignal(senderID, pc.RoomType, pc.RoomID, &SessionDescription{
				Type: "answer",
				SDP:  answer,
			}, nil)
		}
	}

	if sig.ICE != nil {
		if err := conn.AddICECandidate(sig.ICE.Candidate, sig.ICE.SDPMid, sig.ICE.SDPMLineIndex); err != nil {
			pm.logger.Warn("failed to add ICE candidate", "peer", senderID, "error", err)
		}
	}
}

// RemovePeer cleans up the connection for a peer that left.
func (pm *PeerManager) RemovePeer(peerID string) {
	pm.mu.Lock()
	pc, exists := pm.peers[peerID]
	if exists {
		delete(pm.peers, peerID)
	}
	pm.mu.Unlock()

	if exists && pc.Conn != nil {
		pc.Conn.Close()
	}
}

// Close closes all peer connections.
func (pm *PeerManager) Close() {
	pm.mu.Lock()
	peers := make(map[string]*PeerConn, len(pm.peers))
	for k, v := range pm.peers {
		peers[k] = v
	}
	pm.peers = make(map[string]*PeerConn)
	pm.mu.Unlock()

	for _, pc := range peers {
		if pc.Conn != nil {
			pc.Conn.Close()
		}
	}
}

// GetPeerConn returns the WebRTC connection for a peer, or nil if not found.
func (pm *PeerManager) GetPeerConn(peerID string) *webrtc.Connection {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pc, ok := pm.peers[peerID]; ok {
		return pc.Conn
	}
	return nil
}

// GetPeerRouting returns the roomType and roomID for a peer, used for
// directing WebSocket messages to a specific peer.
func (pm *PeerManager) GetPeerRouting(peerID string) (roomType, roomID string, ok bool) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pc, found := pm.peers[peerID]; found {
		return pc.RoomType, pc.RoomID, true
	}
	return "", "", false
}

// PeerIDs returns a snapshot of connected peer IDs.
func (pm *PeerManager) PeerIDs() []string {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	ids := make([]string, 0, len(pm.peers))
	for id := range pm.peers {
		ids = append(ids, id)
	}
	return ids
}

// wireConnection sets up ICE candidate relay, data channel, and close handlers
// for a WebRTC connection.
func (pm *PeerManager) wireConnection(conn *webrtc.Connection, peerID, roomType, roomID string) {
	conn.SetICECandidateHandler(func(candidate, mid string, mLineIndex uint16) {
		_ = pm.client.SendSignal(peerID, roomType, roomID, nil, &ICECandidate{
			Candidate:     candidate,
			SDPMid:        mid,
			SDPMLineIndex: mLineIndex,
		})
	})

	conn.SetOpenHandler(func() {
		if pm.callbacks.OnPeerConnected != nil {
			pm.callbacks.OnPeerConnected(peerID)
		}
	})

	conn.SetHandler(func(data []byte, isString bool) {
		if pm.callbacks.OnDataReceived != nil {
			pm.callbacks.OnDataReceived(peerID, data, isString)
		}
	})

	conn.SetCloseHandler(func() {
		pm.mu.Lock()
		delete(pm.peers, peerID)
		pm.mu.Unlock()
		if pm.callbacks.OnPeerDisconnected != nil {
			pm.callbacks.OnPeerDisconnected(peerID)
		}
	})
}

// RTCConfigFromWSConfig converts the server's WSConfig into a webrtc.Config.
func RTCConfigFromWSConfig(ws WSConfig) webrtc.Config {
	iceServers := make([]webrtc.ICEServer, len(ws.WSConfig.RTCConfig.ICEServers))
	for i, s := range ws.WSConfig.RTCConfig.ICEServers {
		iceServers[i] = webrtc.ICEServer{
			URL:        s.URL,
			Username:   s.Username,
			Credential: s.Credential,
		}
	}
	return webrtc.Config{RTCServers: iceServers}
}
