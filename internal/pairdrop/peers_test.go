package pairdrop

import (
	"log/slog"
	"os"
	"sync"
	"testing"
)

// mockSignalingClient records calls to SendSignal for verification.
type mockSignalingClient struct {
	mu      sync.Mutex
	signals []Signal
}

func (m *mockSignalingClient) SendSignal(to, roomType, roomID string, sdp *SessionDescription, ice *ICECandidate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.signals = append(m.signals, Signal{
		To:       to,
		RoomType: roomType,
		RoomID:   roomID,
		SDP:      sdp,
		ICE:      ice,
	})
	return nil
}

func (m *mockSignalingClient) getSignals() []Signal {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Signal, len(m.signals))
	copy(out, m.signals)
	return out
}

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestNewPeerManager(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())
	if pm == nil {
		t.Fatal("NewPeerManager returned nil")
	}
	if len(pm.PeerIDs()) != 0 {
		t.Errorf("new PeerManager should have 0 peers, got %d", len(pm.PeerIDs()))
	}
}

func TestPeerManager_ConnectToPeer_Deduplicate(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())

	// ConnectToPeer will fail to create a real WebRTC connection in unit tests
	// (no real ICE servers), but we can verify deduplication: calling twice
	// with the same peerID should not panic.
	pm.ConnectToPeer("peer-1", "ip", "room-1")
	pm.ConnectToPeer("peer-1", "ip", "room-1")
}

func TestPeerManager_RemovePeer_Nonexistent(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())

	// Removing a nonexistent peer should not panic.
	pm.RemovePeer("does-not-exist")
}

func TestPeerManager_Close_Empty(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())

	// Closing an empty PeerManager should not panic.
	pm.Close()
}

func TestPeerManager_HandleSignal_NoSender(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())

	// Signal with no sender should be ignored.
	pm.HandleSignal(Signal{
		SDP: &SessionDescription{Type: "offer", SDP: "v=0\r\n"},
	})

	if len(pm.PeerIDs()) != 0 {
		t.Errorf("expected 0 peers after signal with no sender, got %d", len(pm.PeerIDs()))
	}
}

func TestPeerManager_HandleSignal_EmptySenderID(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())

	// Signal with empty sender ID should be ignored.
	pm.HandleSignal(Signal{
		Sender: &PeerInfo{ID: ""},
		SDP:    &SessionDescription{Type: "offer", SDP: "v=0\r\n"},
	})

	if len(pm.PeerIDs()) != 0 {
		t.Errorf("expected 0 peers after signal with empty sender ID, got %d", len(pm.PeerIDs()))
	}
}

func TestPeerManager_GetPeerConn_Nonexistent(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())

	conn := pm.GetPeerConn("does-not-exist")
	if conn != nil {
		t.Error("expected nil connection for nonexistent peer")
	}
}

func TestPeerManager_ConcurrentConnectAndSignal(t *testing.T) {
	mock := &mockSignalingClient{}
	pm := NewPeerManager(mock, quietLogger())

	const peerID = "race-peer"
	const goroutines = 10

	// Launch many concurrent ConnectToPeer and HandleSignal calls for the
	// same peerID. Before the sentinel fix, this could create duplicate
	// connections with the first one leaking.
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				pm.ConnectToPeer(peerID, "ip", "room-1")
			} else {
				pm.HandleSignal(Signal{
					Sender:   &PeerInfo{ID: peerID},
					RoomType: "ip",
					RoomID:   "room-1",
				})
			}
		}(i)
	}
	wg.Wait()

	// Exactly one peer entry should exist.
	ids := pm.PeerIDs()
	if len(ids) != 1 {
		t.Fatalf("expected 1 peer after concurrent ops, got %d", len(ids))
	}
	if ids[0] != peerID {
		t.Errorf("expected peer ID %q, got %q", peerID, ids[0])
	}

	// Close should not panic or leak.
	pm.Close()
}

func TestRTCConfigFromWSConfig(t *testing.T) {
	ws := WSConfig{
		WSConfig: WSConfigDetails{
			RTCConfig: RTCConfig{
				ICEServers: []ICEServer{
					{URL: "stun:stun.example.com:3478"},
					{URL: "turn:turn.example.com:3478", Username: "user", Credential: "pass"},
				},
			},
		},
	}

	cfg := RTCConfigFromWSConfig(ws)

	if len(cfg.RTCServers) != 2 {
		t.Fatalf("expected 2 ICE servers, got %d", len(cfg.RTCServers))
	}

	if cfg.RTCServers[0].URL != "stun:stun.example.com:3478" {
		t.Errorf("expected stun URL, got %q", cfg.RTCServers[0].URL)
	}

	if cfg.RTCServers[1].URL != "turn:turn.example.com:3478" {
		t.Errorf("expected turn URL, got %q", cfg.RTCServers[1].URL)
	}
	if cfg.RTCServers[1].Username != "user" {
		t.Errorf("expected username 'user', got %q", cfg.RTCServers[1].Username)
	}
	if cfg.RTCServers[1].Credential != "pass" {
		t.Errorf("expected credential 'pass', got %q", cfg.RTCServers[1].Credential)
	}
}

func TestRTCConfigFromWSConfig_Empty(t *testing.T) {
	ws := WSConfig{}
	cfg := RTCConfigFromWSConfig(ws)
	if len(cfg.RTCServers) != 0 {
		t.Errorf("expected 0 ICE servers from empty config, got %d", len(cfg.RTCServers))
	}
}
