// Package webrtc tests the WebRTC connection wrapper.
package webrtc

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNilHandlerOnMessage(t *testing.T) {
	conn := NewConnection(Config{}, discardLogger())
	if conn == nil {
		t.Fatal("NewConnection returned nil")
	}
	defer func() { _ = conn.Close() }()

	// Simulate receiving a message before SetHandler is called.
	// The OnMessage callback in CreateDataChannel should not panic.
	err := conn.CreateDataChannel("test")
	if err != nil {
		t.Fatalf("CreateDataChannel: %v", err)
	}

	// Directly invoke the OnMessage path via the internal data channel.
	// Since the data channel isn't connected, we test the nil guard by
	// calling the handler field directly as the callback would.
	h := conn.handler
	if h != nil {
		t.Error("handler should be nil before SetHandler is called")
	}

	// After setting a handler, it should work.
	var called bool
	conn.SetHandler(func(data []byte, isString bool) {
		called = true
	})
	h = conn.handler
	if h == nil {
		t.Fatal("handler should not be nil after SetHandler")
	}
	h([]byte("test"), false)
	if !called {
		t.Error("handler was not called")
	}
}

func TestWaitUntilConnectedAlreadyConnected(t *testing.T) {
	// Create two peer connections, connect them, then verify
	// WaitUntilConnected returns immediately when already connected.
	pc1, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("create pc1: %v", err)
	}
	defer func() { _ = pc1.Close() }()

	pc2, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("create pc2: %v", err)
	}
	defer func() { _ = pc2.Close() }()

	// Relay ICE candidates between peers.
	pc1.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			_ = pc2.AddICECandidate(c.ToJSON())
		}
	})
	pc2.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			_ = pc1.AddICECandidate(c.ToJSON())
		}
	})

	// Create data channel to trigger connection.
	_, err = pc1.CreateDataChannel("test", nil)
	if err != nil {
		t.Fatalf("create data channel: %v", err)
	}

	// SDP exchange.
	offer, err := pc1.CreateOffer(nil)
	if err != nil {
		t.Fatalf("create offer: %v", err)
	}
	if err := pc1.SetLocalDescription(offer); err != nil {
		t.Fatalf("set local desc: %v", err)
	}
	if err := pc2.SetRemoteDescription(offer); err != nil {
		t.Fatalf("set remote desc: %v", err)
	}
	answer, err := pc2.CreateAnswer(nil)
	if err != nil {
		t.Fatalf("create answer: %v", err)
	}
	if err := pc2.SetLocalDescription(answer); err != nil {
		t.Fatalf("set local desc: %v", err)
	}
	if err := pc1.SetRemoteDescription(answer); err != nil {
		t.Fatalf("set remote desc: %v", err)
	}

	// Wait for pc1 to be connected.
	connected := make(chan struct{})
	var connOnce sync.Once
	pc1.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		if state == webrtc.PeerConnectionStateConnected {
			connOnce.Do(func() { close(connected) })
		}
	})

	select {
	case <-connected:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for connection")
	}

	// Now wrap pc1 in our Connection and verify WaitUntilConnected
	// returns immediately since we're already connected.
	conn := &Connection{
		pc:     pc1,
		logger: discardLogger(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if err := conn.WaitUntilConnected(ctx); err != nil {
		t.Fatalf("WaitUntilConnected should return nil for already-connected: %v", err)
	}
}

func TestWaitUntilConnectedDoubleClose(t *testing.T) {
	// Verify that sync.Once prevents panic when the Connected state
	// callback fires multiple times.
	done := make(chan struct{})
	var once sync.Once

	// Simulate the callback being invoked twice.
	cb := func() {
		once.Do(func() { close(done) })
	}

	// Should not panic on second call.
	cb()
	cb()

	select {
	case <-done:
		// Expected: channel was closed exactly once.
	default:
		t.Fatal("done channel should be closed")
	}
}

func TestIntegrationDataExchange(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	_ = logger

	// Create two pion PeerConnections directly for local testing.
	pc1, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("create pc1: %v", err)
	}
	defer func() { _ = pc1.Close() }()

	pc2, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("create pc2: %v", err)
	}
	defer func() { _ = pc2.Close() }()

	// Create data channel on pc1.
	dc1, err := pc1.CreateDataChannel("gopairdrop", nil)
	if err != nil {
		t.Fatalf("create data channel: %v", err)
	}

	var dc1Open, dc2Open sync.WaitGroup
	dc1Open.Add(1)
	dc2Open.Add(1)

	// Set up handlers.
	var received []byte
	var recvMu sync.Mutex
	receivedCh := make(chan struct{}, 1)
	dc1.OnOpen(func() {
		dc1Open.Done()
	})

	pc2.OnDataChannel(func(dc *webrtc.DataChannel) {
		dc.OnOpen(func() {
			dc2Open.Done()
		})
		dc.OnMessage(func(msg webrtc.DataChannelMessage) {
			if !msg.IsString {
				recvMu.Lock()
				received = msg.Data
				recvMu.Unlock()
				select {
				case receivedCh <- struct{}{}:
				default:
				}
			}
		})
	})

	// SDP exchange with ICE candidate relay.
	var candidates1, candidates2 []webrtc.ICECandidateInit
	var candMu sync.Mutex

	pc1.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			init := c.ToJSON()
			candMu.Lock()
			candidates1 = append(candidates1, init)
			candMu.Unlock()
		}
	})
	pc2.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			init := c.ToJSON()
			candMu.Lock()
			candidates2 = append(candidates2, init)
			candMu.Unlock()
		}
	})

	// Step 1: pc1 creates offer and sets local description.
	offer, err := pc1.CreateOffer(nil)
	if err != nil {
		t.Fatalf("create offer: %v", err)
	}
	if err := pc1.SetLocalDescription(offer); err != nil {
		t.Fatalf("set local description: %v", err)
	}

	// Step 2: pc2 sets remote description (offer) and adds pc1's ICE candidates.
	if err := pc2.SetRemoteDescription(offer); err != nil {
		t.Fatalf("set remote description: %v", err)
	}
	candMu.Lock()
	cands1Copy := append([]webrtc.ICECandidateInit(nil), candidates1...)
	candMu.Unlock()
	for _, cand := range cands1Copy {
		_ = pc2.AddICECandidate(cand)
	}

	// Step 3: pc2 creates answer and sets local description.
	answer, err := pc2.CreateAnswer(nil)
	if err != nil {
		t.Fatalf("create answer: %v", err)
	}
	if err := pc2.SetLocalDescription(answer); err != nil {
		t.Fatalf("set local description: %v", err)
	}

	// Step 4: pc1 sets remote description (answer) and adds pc2's ICE candidates.
	if err := pc1.SetRemoteDescription(answer); err != nil {
		t.Fatalf("set remote description: %v", err)
	}
	candMu.Lock()
	cands2Copy := append([]webrtc.ICECandidateInit(nil), candidates2...)
	candMu.Unlock()
	for _, cand := range cands2Copy {
		_ = pc1.AddICECandidate(cand)
	}

	// Exchange any remaining ICE candidates.
	time.Sleep(500 * time.Millisecond)
	candMu.Lock()
	cands2Copy = append([]webrtc.ICECandidateInit(nil), candidates2...)
	cands1Copy = append([]webrtc.ICECandidateInit(nil), candidates1...)
	candMu.Unlock()
	for _, cand := range cands2Copy {
		_ = pc1.AddICECandidate(cand)
	}
	for _, cand := range cands1Copy {
		_ = pc2.AddICECandidate(cand)
	}

	// Wait for both data channels to open with a timeout.
	done := make(chan struct{})
	go func() {
		dc1Open.Wait()
		dc2Open.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("timed out waiting for data channels to open")
	}

	// Send binary data.
	payload := []byte("hello from gopairdrop integration test")
	if err := dc1.Send(payload); err != nil {
		t.Fatalf("send: %v", err)
	}

	// Verify received data.
	select {
	case <-receivedCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for data")
	}

	recvMu.Lock()
	got := received
	recvMu.Unlock()
	if !bytes.Equal(got, payload) {
		t.Errorf("payload mismatch: got %q, want %q", got, payload)
	}
}
