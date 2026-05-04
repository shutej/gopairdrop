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
	dc1.OnOpen(func() {
		dc1Open.Done()
	})

	pc2.OnDataChannel(func(dc *webrtc.DataChannel) {
		dc.OnOpen(func() {
			dc2Open.Done()
		})
		dc.OnMessage(func(msg webrtc.DataChannelMessage) {
			if !msg.IsString {
				received = msg.Data
			}
		})
	})

	// SDP exchange with ICE candidate relay.
	var candidates1, candidates2 []webrtc.ICECandidateInit

	pc1.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			init := c.ToJSON()
			candidates1 = append(candidates1, init)
		}
	})
	pc2.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			init := c.ToJSON()
			candidates2 = append(candidates2, init)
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
	for _, cand := range candidates1 {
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
	for _, cand := range candidates2 {
		_ = pc1.AddICECandidate(cand)
	}

	// Exchange any remaining ICE candidates.
	time.Sleep(500 * time.Millisecond)
	for _, cand := range candidates2 {
		_ = pc1.AddICECandidate(cand)
	}
	for _, cand := range candidates1 {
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
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timed out waiting for data: got %q, want %q", received, payload)
		default:
			if len(received) > 0 {
				if !bytes.Equal(received, payload) {
					t.Errorf("payload mismatch: got %q, want %q", received, payload)
				}
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}
