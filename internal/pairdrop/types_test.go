package pairdrop

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"
)

func TestParseMessage_WSConfig(t *testing.T) {
	data := `{"type":"ws-config","wsConfig":{"rtcConfig":{"sdpSemantics":"unified-plan","iceServers":[{"urls":"stun:stun.pairdrop.net:3478"}]},"wsFallback":false}}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	cfg, ok := msg.(*WSConfig)
	if !ok {
		t.Fatalf("expected *WSConfig, got %T", msg)
	}
	if cfg.WSConfig.RTCConfig.SDPSemantics != "unified-plan" {
		t.Errorf("expected unified-plan, got %s", cfg.WSConfig.RTCConfig.SDPSemantics)
	}
	if len(cfg.WSConfig.RTCConfig.ICEServers) != 1 {
		t.Errorf("expected 1 ICE server, got %d", len(cfg.WSConfig.RTCConfig.ICEServers))
	}
}

func TestParseMessage_DisplayName(t *testing.T) {
	data := `{"type":"display-name","displayName":"Test User","deviceName":"MacBook","peerId":"test-id","peerIdHash":"test-hash"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	dn, ok := msg.(*DisplayName)
	if !ok {
		t.Fatalf("expected *DisplayName, got %T", msg)
	}
	if dn.DisplayName != "Test User" {
		t.Errorf("expected Test User, got %s", dn.DisplayName)
	}
	if dn.DeviceName != "MacBook" {
		t.Errorf("expected MacBook, got %s", dn.DeviceName)
	}
}

func TestParseMessage_PeerJoined(t *testing.T) {
	data := `{"type":"peer-joined","peer":{"id":"peer1","name":{"displayName":"Alice","deviceName":"iPhone"},"rtcSupported":true},"roomType":"ip","roomId":"room1"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	pj, ok := msg.(*PeerJoined)
	if !ok {
		t.Fatalf("expected *PeerJoined, got %T", msg)
	}
	if pj.Peer.ID != "peer1" {
		t.Errorf("expected peer1, got %s", pj.Peer.ID)
	}
	if pj.Peer.Name.DisplayName != "Alice" {
		t.Errorf("expected Alice, got %s", pj.Peer.Name.DisplayName)
	}
	if !pj.Peer.RTCSupported {
		t.Error("expected rtcSupported=true")
	}
}

func TestParseMessage_Peers(t *testing.T) {
	data := `{"type":"peers","peers":[{"id":"p1","name":{"displayName":"A","deviceName":"D"},"rtcSupported":true},{"id":"p2","name":{"displayName":"B","deviceName":"D2"},"rtcSupported":false}],"roomType":"ip","roomId":"r1"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	p, ok := msg.(*Peers)
	if !ok {
		t.Fatalf("expected *Peers, got %T", msg)
	}
	if len(p.Peers) != 2 {
		t.Fatalf("expected 2 peers, got %d", len(p.Peers))
	}
}

func TestParseMessage_PeerLeft(t *testing.T) {
	data := `{"type":"peer-left","peerId":"peer1","roomType":"ip","roomId":"room1","disconnect":false}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	pl, ok := msg.(*PeerLeft)
	if !ok {
		t.Fatalf("expected *PeerLeft, got %T", msg)
	}
	if pl.PeerID != "peer1" {
		t.Errorf("expected peer1, got %s", pl.PeerID)
	}
}

func TestParseMessage_Signal(t *testing.T) {
	data := `{"type":"signal","to":"peer1","roomType":"ip","roomId":"room1","sdp":{"type":"offer","sdp":"v=0\\r\\n..."},"sender":{"id":"s1","name":{"displayName":"Sender","deviceName":"Dev"},"rtcSupported":true}}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	s, ok := msg.(*Signal)
	if !ok {
		t.Fatalf("expected *Signal, got %T", msg)
	}
	if s.To != "peer1" {
		t.Errorf("expected peer1, got %s", s.To)
	}
	if s.SDP == nil || s.SDP.Type != "offer" {
		t.Errorf("expected SDP offer, got %+v", s.SDP)
	}
}

func TestParseMessage_Signal_ICE(t *testing.T) {
	data := `{"type":"signal","to":"peer1","roomType":"ip","roomId":"room1","ice":{"candidate":"candidate:123456 1 udp 2122260223 192.168.1.1 54322 typ host","sdpMid":"0","sdpMLineIndex":0}}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	s, ok := msg.(*Signal)
	if !ok {
		t.Fatalf("expected *Signal, got %T", msg)
	}
	if s.ICE == nil {
		t.Fatal("expected ICE candidate")
	}
	if s.ICE.Candidate != "candidate:123456 1 udp 2122260223 192.168.1.1 54322 typ host" {
		t.Errorf("unexpected ICE candidate: %s", s.ICE.Candidate)
	}
}

func TestParseMessage_Request(t *testing.T) {
	data := `{"type":"request","header":[{"name":"test.pdf","mime":"application/pdf","size":1024}],"totalSize":1024,"imagesOnly":false}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	r, ok := msg.(*Request)
	if !ok {
		t.Fatalf("expected *Request, got %T", msg)
	}
	if len(r.Header) != 1 {
		t.Fatalf("expected 1 header, got %d", len(r.Header))
	}
	if r.Header[0].Name != "test.pdf" {
		t.Errorf("expected test.pdf, got %s", r.Header[0].Name)
	}
}

func TestParseMessage_RequestWithSender(t *testing.T) {
	data := `{"type":"request","sender":{"id":"peer-abc","name":{"displayName":"Alice","deviceName":"Laptop"},"rtcSupported":true},"header":[{"name":"photo.jpg","mime":"image/jpeg","size":2048}],"totalSize":2048}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	r, ok := msg.(*Request)
	if !ok {
		t.Fatalf("expected *Request, got %T", msg)
	}
	if r.Sender == nil {
		t.Fatal("expected Sender to be set")
	}
	if r.Sender.ID != "peer-abc" {
		t.Errorf("expected sender ID peer-abc, got %s", r.Sender.ID)
	}
	if r.Sender.Name.DisplayName != "Alice" {
		t.Errorf("expected sender display name Alice, got %s", r.Sender.Name.DisplayName)
	}
	if len(r.Header) != 1 {
		t.Fatalf("expected 1 header, got %d", len(r.Header))
	}
	if r.Header[0].Name != "photo.jpg" {
		t.Errorf("expected photo.jpg, got %s", r.Header[0].Name)
	}
}

func TestParseMessage_FilesTransferResponse(t *testing.T) {
	data := `{"type":"files-transfer-response","accepted":true}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	resp, ok := msg.(*FilesTransferResponse)
	if !ok {
		t.Fatalf("expected *FilesTransferResponse, got %T", msg)
	}
	if !resp.Accepted {
		t.Error("expected accepted=true")
	}
}

func TestParseMessage_FileHeader(t *testing.T) {
	data := `{"type":"header","size":2048,"name":"image.png","mime":"image/png"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	fh, ok := msg.(*FileHeader)
	if !ok {
		t.Fatalf("expected *FileHeader, got %T", msg)
	}
	if fh.Name != "image.png" {
		t.Errorf("expected image.png, got %s", fh.Name)
	}
	if fh.Size != 2048 {
		t.Errorf("expected size 2048, got %d", fh.Size)
	}
}

func TestParseMessage_Partition(t *testing.T) {
	data := `{"type":"partition","offset":1048576}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	p, ok := msg.(*Partition)
	if !ok {
		t.Fatalf("expected *Partition, got %T", msg)
	}
	if p.Offset != 1048576 {
		t.Errorf("expected offset 1048576, got %d", p.Offset)
	}
}

func TestParseMessage_PartitionReceived(t *testing.T) {
	data := `{"type":"partition-received","offset":1048576}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*PartitionReceived)
	if !ok {
		t.Fatalf("expected *PartitionReceived, got %T", msg)
	}
}

func TestParseMessage_Progress(t *testing.T) {
	data := `{"type":"progress","progress":0.5}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	p, ok := msg.(*Progress)
	if !ok {
		t.Fatalf("expected *Progress, got %T", msg)
	}
	if p.Progress != 0.5 {
		t.Errorf("expected progress 0.5, got %f", p.Progress)
	}
}

func TestParseMessage_FileTransferComplete(t *testing.T) {
	data := `{"type":"file-transfer-complete"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*FileTransferComplete)
	if !ok {
		t.Fatalf("expected *FileTransferComplete, got %T", msg)
	}
}

func TestParseMessage_MessageTransferComplete(t *testing.T) {
	data := `{"type":"message-transfer-complete"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*MessageTransferComplete)
	if !ok {
		t.Fatalf("expected *MessageTransferComplete, got %T", msg)
	}
}

func TestParseMessage_Text(t *testing.T) {
	data := `{"type":"text","text":"SGVsbG8gV29ybGQ="}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	txt, ok := msg.(*Text)
	if !ok {
		t.Fatalf("expected *Text, got %T", msg)
	}
	if txt.Text != "SGVsbG8gV29ybGQ=" {
		t.Errorf("expected base64 text, got %s", txt.Text)
	}
}

func TestParseMessage_PublicRoomCreated(t *testing.T) {
	data := `{"type":"public-room-created","roomId":"abc12"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	prc, ok := msg.(*PublicRoomCreated)
	if !ok {
		t.Fatalf("expected *PublicRoomCreated, got %T", msg)
	}
	if prc.RoomID != "abc12" {
		t.Errorf("expected abc12, got %s", prc.RoomID)
	}
}

func TestParseMessage_PublicRoomIDInvalid(t *testing.T) {
	data := `{"type":"public-room-id-invalid","publicRoomId":"xyz"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	pr, ok := msg.(*PublicRoomIDInvalid)
	if !ok {
		t.Fatalf("expected *PublicRoomIDInvalid, got %T", msg)
	}
	if pr.PublicRoomID != "xyz" {
		t.Errorf("expected xyz, got %s", pr.PublicRoomID)
	}
}

func TestParseMessage_PairDeviceInitiated(t *testing.T) {
	data := `{"type":"pair-device-initiated","roomSecret":"secret123","pairKey":"123456"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	pd, ok := msg.(*PairDeviceInitiated)
	if !ok {
		t.Fatalf("expected *PairDeviceInitiated, got %T", msg)
	}
	if pd.RoomSecret != "secret123" {
		t.Errorf("expected secret123, got %s", pd.RoomSecret)
	}
	if pd.PairKey != "123456" {
		t.Errorf("expected 123456, got %s", pd.PairKey)
	}
}

func TestParseMessage_PairDeviceJoined(t *testing.T) {
	data := `{"type":"pair-device-joined","roomSecret":"secret123","peerId":"peer1"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*PairDeviceJoined)
	if !ok {
		t.Fatalf("expected *PairDeviceJoined, got %T", msg)
	}
}

func TestParseMessage_PairDeviceJoinKeyInvalid(t *testing.T) {
	data := `{"type":"pair-device-join-key-invalid","pairKey":"000000"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*PairDeviceJoinKeyInvalid)
	if !ok {
		t.Fatalf("expected *PairDeviceJoinKeyInvalid, got %T", msg)
	}
}

func TestParseMessage_PairDeviceCanceled(t *testing.T) {
	data := `{"type":"pair-device-canceled","pairKey":"123456"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*PairDeviceCanceled)
	if !ok {
		t.Fatalf("expected *PairDeviceCanceled, got %T", msg)
	}
}

func TestParseMessage_PublicRoomLeft(t *testing.T) {
	data := `{"type":"public-room-left"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*PublicRoomLeft)
	if !ok {
		t.Fatalf("expected *PublicRoomLeft, got %T", msg)
	}
}

func TestParseMessage_Disconnect(t *testing.T) {
	data := `{"type":"disconnect"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage failed: %v", err)
	}
	_, ok := msg.(*Disconnect)
	if !ok {
		t.Fatalf("expected *Disconnect, got %T", msg)
	}
}

func TestParseMessage_UnknownType(t *testing.T) {
	data := `{"type":"unknown-type"}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage should not error on unknown type: %v", err)
	}
	if msg != nil {
		t.Error("expected nil for unknown message type")
	}
}

func TestParseMessage_InvalidJSON(t *testing.T) {
	data := `{"type":"invalid`
	_, err := ParseMessage([]byte(data))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseMessage_Empty(t *testing.T) {
	data := `{}`
	msg, err := ParseMessage([]byte(data))
	if err != nil {
		t.Fatalf("ParseMessage should not error on empty object: %v", err)
	}
	if msg != nil {
		t.Error("expected nil for empty message type")
	}
}

func TestRoundTrip_WSConfig(t *testing.T) {
	original := &WSConfig{
		Type: MessageWSConfig,
		WSConfig: WSConfigDetails{
			RTCConfig: RTCConfig{
				SDPSemantics: "unified-plan",
				ICEServers: []ICEServer{
					{URL: "stun:stun.pairdrop.net:3478"},
					{URL: "turn:turn.pairdrop.net:3478"},
				},
			},
			WSFallback: false,
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage: %v", err)
	}
	result, ok := parsed.(*WSConfig)
	if !ok {
		t.Fatalf("expected *WSConfig, got %T", parsed)
	}
	if result.WSConfig.RTCConfig.SDPSemantics != original.WSConfig.RTCConfig.SDPSemantics {
		t.Errorf("SDPSemantics mismatch: got %s, want %s", result.WSConfig.RTCConfig.SDPSemantics, original.WSConfig.RTCConfig.SDPSemantics)
	}
	if len(result.WSConfig.RTCConfig.ICEServers) != len(original.WSConfig.RTCConfig.ICEServers) {
		t.Errorf("ICEServers count mismatch: got %d, want %d", len(result.WSConfig.RTCConfig.ICEServers), len(original.WSConfig.RTCConfig.ICEServers))
	}
}

func TestRoundTrip_PeerJoined(t *testing.T) {
	original := &PeerJoined{
		Type:     MessagePeerJoined,
		RoomType: "ip",
		RoomID:   "room1",
		Peer: PeerInfo{
			ID:           "peer1",
			Name:         PeerName{DisplayName: "Alice", DeviceName: "iPhone"},
			RTCSupported: true,
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage: %v", err)
	}
	result, ok := parsed.(*PeerJoined)
	if !ok {
		t.Fatalf("expected *PeerJoined, got %T", parsed)
	}
	if result.Peer.ID != original.Peer.ID {
		t.Errorf("peer ID mismatch: got %s, want %s", result.Peer.ID, original.Peer.ID)
	}
	if result.Peer.Name.DisplayName != original.Peer.Name.DisplayName {
		t.Errorf("displayName mismatch: got %s, want %s", result.Peer.Name.DisplayName, original.Peer.Name.DisplayName)
	}
}

func TestRoundTrip_Request(t *testing.T) {
	original := &Request{
		Type:       MessageRequest,
		Header:     []FileHeaderItem{{Name: "test.pdf", MIME: "application/pdf", Size: 1024}},
		TotalSize:  1024,
		ImagesOnly: false,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage: %v", err)
	}
	result, ok := parsed.(*Request)
	if !ok {
		t.Fatalf("expected *Request, got %T", parsed)
	}
	if len(result.Header) != 1 {
		t.Fatalf("expected 1 header, got %d", len(result.Header))
	}
	if result.Header[0].Name != original.Header[0].Name {
		t.Errorf("header name mismatch: got %s, want %s", result.Header[0].Name, original.Header[0].Name)
	}
}

func TestRoundTrip_Signal(t *testing.T) {
	original := &Signal{
		Type:     MessageSignal,
		To:       "peer1",
		RoomType: "ip",
		RoomID:   "room1",
		SDP:      &SessionDescription{Type: "offer", SDP: "v=0\r\no=- 123456 2 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\nm=application 9 TCP/DTLS/SCTP webrtc-datachannel\r\nc=IN IP4 0.0.0.0\r\na=ice-ufrag:abc\r\na=ice-pwd:def\r\na=fingerprint:sha-256 ABCD\r\na=sctp-port:5000\r\n"},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage: %v", err)
	}
	result, ok := parsed.(*Signal)
	if !ok {
		t.Fatalf("expected *Signal, got %T", parsed)
	}
	if result.SDP.Type != original.SDP.Type {
		t.Errorf("SDP type mismatch: got %s, want %s", result.SDP.Type, original.SDP.Type)
	}
}

func TestRoundTrip_FileHeader(t *testing.T) {
	original := &FileHeader{
		Type: MessageHeader,
		Size: 4096,
		Name: "video.mp4",
		MIME: "video/mp4",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage: %v", err)
	}
	result, ok := parsed.(*FileHeader)
	if !ok {
		t.Fatalf("expected *FileHeader, got %T", parsed)
	}
	if result.Name != original.Name {
		t.Errorf("name mismatch: got %s, want %s", result.Name, original.Name)
	}
	if result.Size != original.Size {
		t.Errorf("size mismatch: got %d, want %d", result.Size, original.Size)
	}
}

func TestRoundTrip_Text(t *testing.T) {
	original := &Text{
		Type: MessageText,
		Text: "SGVsbG8gV29ybGQ=",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage: %v", err)
	}
	result, ok := parsed.(*Text)
	if !ok {
		t.Fatalf("expected *Text, got %T", parsed)
	}
	if result.Text != original.Text {
		t.Errorf("text mismatch: got %s, want %s", result.Text, original.Text)
	}
}

func TestRoundTrip_PublicRoomCreated(t *testing.T) {
	original := &PublicRoomCreated{
		Type:   MessagePublicRoomCreated,
		RoomID: "xyz99",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage: %v", err)
	}
	result, ok := parsed.(*PublicRoomCreated)
	if !ok {
		t.Fatalf("expected *PublicRoomCreated, got %T", parsed)
	}
	if result.RoomID != original.RoomID {
		t.Errorf("roomID mismatch: got %s, want %s", result.RoomID, original.RoomID)
	}
}

func testClient() *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		events: defaultEvents(),
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		ctx:    ctx,
		cancel: cancel,
	}
}

func TestDispatchDisplayName_UpdatesPeerIDAndHash(t *testing.T) {
	c := testClient()
	defer c.cancel()
	c.peerID = "original-id"
	c.peerHash = ""

	// Simulate server sending display-name with its authoritative peer ID and hash.
	c.dispatch(&DisplayName{
		Type:        MessageDisplayName,
		DisplayName: "Test User",
		DeviceName:  "MacBook",
		PeerID:      "server-assigned-id",
		PeerIDHash:  "server-computed-hash",
	})

	if c.PeerID() != "server-assigned-id" {
		t.Errorf("expected peer ID 'server-assigned-id', got %q", c.PeerID())
	}
	if c.PeerIDHash() != "server-computed-hash" {
		t.Errorf("expected peer hash 'server-computed-hash', got %q", c.PeerIDHash())
	}
}

func TestDispatchDisplayName_KeepsOriginalWhenEmpty(t *testing.T) {
	c := testClient()
	defer c.cancel()
	c.peerID = "original-id"
	c.peerHash = "original-hash"

	// Empty fields should not overwrite existing values.
	c.dispatch(&DisplayName{
		Type:        MessageDisplayName,
		DisplayName: "Test User",
		DeviceName:  "MacBook",
		PeerID:      "",
		PeerIDHash:  "",
	})

	if c.PeerID() != "original-id" {
		t.Errorf("expected peer ID 'original-id', got %q", c.PeerID())
	}
	if c.PeerIDHash() != "original-hash" {
		t.Errorf("expected peer hash 'original-hash', got %q", c.PeerIDHash())
	}
}

func TestDispatchDisplayName_ConcurrentPeerIDAccess(t *testing.T) {
	c := testClient()
	defer c.cancel()

	// Drain the DisplayName channel so dispatchCritical doesn't block.
	drainDone := make(chan struct{})
	go func() {
		defer close(drainDone)
		for {
			select {
			case <-c.events.DisplayName:
			case <-c.ctx.Done():
				return
			}
		}
	}()

	const goroutines = 100
	var wg sync.WaitGroup
	wg.Add(goroutines * 2)

	// Writers: dispatch DisplayName messages that update peerID and peerHash.
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			c.dispatch(&DisplayName{
				Type:       MessageDisplayName,
				PeerID:     fmt.Sprintf("peer-%d", i),
				PeerIDHash: fmt.Sprintf("hash-%d", i),
			})
		}(i)
	}

	// Readers: concurrently read PeerID and PeerIDHash.
	for range goroutines {
		go func() {
			defer wg.Done()
			_ = c.PeerID()
			_ = c.PeerIDHash()
		}()
	}

	wg.Wait()

	// After all dispatches complete, both fields should be non-empty.
	if c.PeerID() == "" {
		t.Error("expected PeerID to be non-empty after concurrent dispatches")
	}
	if c.PeerIDHash() == "" {
		t.Error("expected PeerIDHash to be non-empty after concurrent dispatches")
	}
}

func TestDispatchCritical_DeliversWhenBufferAvailable(t *testing.T) {
	c := testClient()
	defer c.cancel()

	c.dispatch(&Signal{
		Type: MessageSignal,
		To:   "peer1",
		SDP:  &SessionDescription{Type: "offer", SDP: "v=0"},
	})

	select {
	case sig := <-c.events.Signal:
		if sig.To != "peer1" {
			t.Errorf("expected To=peer1, got %s", sig.To)
		}
	default:
		t.Fatal("expected Signal to be delivered")
	}
}

func TestDispatchCritical_BlocksUntilContextCancelled(t *testing.T) {
	c := testClient()

	// Fill the Signal channel buffer completely.
	for range 64 {
		c.events.Signal <- Signal{}
	}

	// dispatch should block until context is cancelled.
	done := make(chan struct{})
	go func() {
		c.dispatch(&Signal{
			Type: MessageSignal,
			To:   "peer1",
		})
		close(done)
	}()

	// Cancel the context to unblock the dispatch.
	c.cancel()

	<-done // Should complete now that context is cancelled.
}

func TestDispatchNonCritical_DropsWhenBufferFull(t *testing.T) {
	c := testClient()
	defer c.cancel()

	// Fill the Progress channel buffer completely.
	for range 64 {
		c.events.Progress <- Progress{}
	}

	// dispatch should not block for non-critical messages.
	done := make(chan struct{})
	go func() {
		c.dispatch(&Progress{
			Type:     MessageProgress,
			Progress: 0.5,
		})
		close(done)
	}()

	<-done // Should complete immediately without blocking.

	// Verify the channel is still full with the original messages (new one was dropped).
	if len(c.events.Progress) != 64 {
		t.Errorf("expected channel to remain at 64, got %d", len(c.events.Progress))
	}
}

func TestDispatchCritical_AllCriticalTypesDelivered(t *testing.T) {
	c := testClient()
	defer c.cancel()

	// Dispatch each critical message type and verify delivery.
	c.dispatch(&Signal{Type: MessageSignal, To: "p1"})
	select {
	case <-c.events.Signal:
	default:
		t.Error("Signal not delivered")
	}

	c.dispatch(&Request{Type: MessageRequest, Header: []FileHeaderItem{{Name: "f.txt"}}})
	select {
	case <-c.events.Request:
	default:
		t.Error("Request not delivered")
	}

	c.dispatch(&FilesTransferResponse{Type: MessageFilesTransferResponse, Accepted: true})
	select {
	case <-c.events.FilesTransferResponse:
	default:
		t.Error("FilesTransferResponse not delivered")
	}

	c.dispatch(&FileHeader{Type: MessageHeader, Name: "f.txt", Size: 100})
	select {
	case <-c.events.FileHeader:
	default:
		t.Error("FileHeader not delivered")
	}

	c.dispatch(&PartitionReceived{Type: MessagePartitionReceived, Offset: 0})
	select {
	case <-c.events.PartitionReceived:
	default:
		t.Error("PartitionReceived not delivered")
	}

	c.dispatch(&FileTransferComplete{Type: MessageFileTransferComplete})
	select {
	case <-c.events.FileTransferComplete:
	default:
		t.Error("FileTransferComplete not delivered")
	}

	c.dispatch(&MessageTransferComplete{Type: MessageMessageTransferComplete})
	select {
	case <-c.events.MessageTransferComplete:
	default:
		t.Error("MessageTransferComplete not delivered")
	}

	c.dispatch(&PeerJoined{Type: MessagePeerJoined, Peer: PeerInfo{ID: "p1"}})
	select {
	case <-c.events.PeerJoined:
	default:
		t.Error("PeerJoined not delivered")
	}

	c.dispatch(&Peers{Type: MessagePeers})
	select {
	case <-c.events.Peers:
	default:
		t.Error("Peers not delivered")
	}

	c.dispatch(&PeerLeft{Type: MessagePeerLeft, PeerID: "p1"})
	select {
	case <-c.events.PeerLeft:
	default:
		t.Error("PeerLeft not delivered")
	}

	c.dispatch(&PairDeviceInitiated{Type: MessagePairDeviceInitiated, PairKey: "123"})
	select {
	case <-c.events.PairDeviceInitiated:
	default:
		t.Error("PairDeviceInitiated not delivered")
	}

	c.dispatch(&PairDeviceJoined{Type: MessagePairDeviceJoined, RoomSecret: "s"})
	select {
	case <-c.events.PairDeviceJoined:
	default:
		t.Error("PairDeviceJoined not delivered")
	}

	c.dispatch(&PairDeviceCanceled{Type: MessagePairDeviceCanceled, PairKey: "123"})
	select {
	case <-c.events.PairDeviceCanceled:
	default:
		t.Error("PairDeviceCanceled not delivered")
	}
}
