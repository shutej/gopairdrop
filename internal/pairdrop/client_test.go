package pairdrop

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestServerConfig_PairingURL(t *testing.T) {
	tests := []struct {
		name    string
		webURL  string
		pairKey string
		want    string
	}{
		{
			name:    "empty WebURL returns empty",
			webURL:  "",
			pairKey: "abc123",
			want:    "",
		},
		{
			name:    "simple key",
			webURL:  "https://pairdrop.net",
			pairKey: "abc123",
			want:    "https://pairdrop.net/?pairKey=abc123",
		},
		{
			name:    "key with special characters",
			webURL:  "https://pairdrop.net",
			pairKey: "a&b=c d",
			want:    "https://pairdrop.net/?pairKey=a%26b%3Dc+d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := ServerConfig{WebURL: tt.webURL}
			if got := c.PairingURL(tt.pairKey); got != tt.want {
				t.Errorf("PairingURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestServerConfig_RoomURL(t *testing.T) {
	tests := []struct {
		name     string
		webURL   string
		roomCode string
		want     string
	}{
		{
			name:     "empty WebURL returns empty",
			webURL:   "",
			roomCode: "room1",
			want:     "",
		},
		{
			name:     "simple code",
			webURL:   "https://pairdrop.net",
			roomCode: "room1",
			want:     "https://pairdrop.net/?publicRoomId=room1",
		},
		{
			name:     "code with special characters",
			webURL:   "https://pairdrop.net",
			roomCode: "room/1&x=y",
			want:     "https://pairdrop.net/?publicRoomId=room%2F1%26x%3Dy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := ServerConfig{WebURL: tt.webURL}
			if got := c.RoomURL(tt.roomCode); got != tt.want {
				t.Errorf("RoomURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestIsClosed_InitiallyFalse(t *testing.T) {
	client := NewClient(ServerConfig{URL: "ws://localhost"}, DefaultEventsFunc(), discardLogger())
	if client.IsClosed() {
		t.Error("new client should not be closed")
	}
}

func TestIsClosed_TrueAfterClose(t *testing.T) {
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		// Keep connection alive until client disconnects.
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	client := NewClient(ServerConfig{URL: wsURL}, DefaultEventsFunc(), discardLogger())

	if err := client.Connect(); err != nil {
		t.Fatalf("Connect() failed: %v", err)
	}

	if client.IsClosed() {
		t.Error("connected client should not be closed")
	}

	if err := client.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}

	if !client.IsClosed() {
		t.Error("client should be closed after Close()")
	}
}

func TestReconnect_EstablishesNewConnection(t *testing.T) {
	connectCount := 0
	upgrader := websocket.Upgrader{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connectCount++
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		// Send a ws-config message so the client's readLoop gets something.
		wsConfig := map[string]any{
			"type": "ws-config",
			"wsConfig": map[string]any{
				"rtcConfig": map[string]any{
					"sdpSemantics": "unified-plan",
					"iceServers":   []any{},
				},
				"wsFallback": false,
			},
		}
		data, _ := json.Marshal(wsConfig)
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			return
		}

		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	client := NewClient(ServerConfig{URL: wsURL}, DefaultEventsFunc(), discardLogger())

	if err := client.Connect(); err != nil {
		t.Fatalf("Connect() failed: %v", err)
	}
	firstPeerID := client.PeerID()

	// Simulate disconnect by closing the underlying connection.
	_ = client.conn.Close()

	// Wait for readLoop to detect the close and shut down.
	events := client.Events()
	<-events.Close

	// Reconnect should succeed and get fresh events.
	if err := client.Reconnect(); err != nil {
		t.Fatalf("Reconnect() failed: %v", err)
	}

	if client.IsClosed() {
		t.Error("client should not be closed after Reconnect()")
	}

	// Reconnect generates a new peer ID.
	if client.PeerID() == firstPeerID {
		t.Error("Reconnect() should generate a new peer ID")
	}

	// Fresh events should have a new WSConfig available.
	newEvents := client.Events()
	select {
	case <-newEvents.WSConfig:
		// Expected: server sends ws-config on new connection.
	case <-newEvents.Close:
		t.Fatal("connection closed unexpectedly after reconnect")
	case <-newEvents.Error:
		t.Fatal("error after reconnect")
	}

	if connectCount < 2 {
		t.Errorf("expected at least 2 connections, got %d", connectCount)
	}

	_ = client.Close()
}

func TestReconnect_WaitsForOldReadLoop(t *testing.T) {
	upgrader := websocket.Upgrader{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	client := NewClient(ServerConfig{URL: wsURL}, DefaultEventsFunc(), discardLogger())

	if err := client.Connect(); err != nil {
		t.Fatalf("Connect() failed: %v", err)
	}

	// Close the underlying connection to trigger readLoop exit, but do NOT
	// wait on events.Close — Reconnect must handle this synchronization.
	_ = client.conn.Close()

	// Reconnect should block until the old readLoop exits, then succeed.
	if err := client.Reconnect(); err != nil {
		t.Fatalf("Reconnect() failed: %v", err)
	}

	if client.IsClosed() {
		t.Error("client should not be closed after Reconnect()")
	}

	_ = client.Close()
}
