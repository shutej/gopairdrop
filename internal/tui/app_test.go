package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestApp_HandleKey_UpInPeerList(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1", DisplayName: "Peer1"}, {ID: "p2", DisplayName: "Peer2"}}
	a.selectedPeer = 1

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.selectedPeer != 0 {
		t.Errorf("expected selectedPeer 0, got %d", a.selectedPeer)
	}
}

func TestApp_HandleKey_DownInPeerList(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1", DisplayName: "Peer1"}, {ID: "p2", DisplayName: "Peer2"}}
	a.selectedPeer = 0

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.selectedPeer != 1 {
		t.Errorf("expected selectedPeer 1, got %d", a.selectedPeer)
	}
}

func TestApp_HandleKey_Up_WrapAround(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}
	a.selectedPeer = 0

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.selectedPeer != 2 {
		t.Errorf("expected selectedPeer 2 (wrap around), got %d", a.selectedPeer)
	}
}

func TestApp_HandleKey_Down_WrapAround(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}
	a.selectedPeer = 2

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.selectedPeer != 0 {
		t.Errorf("expected selectedPeer 0 (wrap around), got %d", a.selectedPeer)
	}
}

func TestApp_HandleKey_Up_NoPeers(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{}
	a.selectedPeer = 0

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.selectedPeer != 0 {
		t.Errorf("expected selectedPeer 0 (no peers), got %d", a.selectedPeer)
	}
}

func TestApp_HandleKey_Down_NoPeers(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{}
	a.selectedPeer = 0

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.selectedPeer != 0 {
		t.Errorf("expected selectedPeer 0 (no peers), got %d", a.selectedPeer)
	}
}

func TestApp_HandleKey_Up_NotInPeerList(t *testing.T) {
	a := NewApp()
	a.state = StatePairing
	a.peers = []Peer{{ID: "p1"}}
	a.selectedPeer = 0

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.selectedPeer != 0 {
		t.Errorf("expected selectedPeer 0 (not in peer list state), got %d", a.selectedPeer)
	}
}

func TestApp_HandleKey_Enter_PeerList(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1", DisplayName: "TestPeer", DeviceName: "TestDevice"}}
	a.selectedPeer = 0

	a = a.handleEnter()

	if len(a.messageLog) != 1 {
		t.Fatalf("expected 1 message, got %d", len(a.messageLog))
	}
	if a.messageLog[0].Role != RoleInfo {
		t.Errorf("expected RoleInfo, got %d", a.messageLog[0].Role)
	}
}

func TestApp_HandleKey_Enter_EmptyPeerList(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{}
	a.selectedPeer = 0

	a = a.handleEnter()

	if len(a.messageLog) != 0 {
		t.Errorf("expected 0 messages for empty peer list, got %d", len(a.messageLog))
	}
}

func TestApp_HandleKey_Esc_FromInput(t *testing.T) {
	a := NewApp()
	a.showInput = true
	a.input = "test"

	a = a.handleEsc()

	if a.showInput {
		t.Error("expected showInput to be false after Escape")
	}
	if a.input != "" {
		t.Errorf("expected input to be cleared, got %q", a.input)
	}
}

func TestApp_HandleKey_Esc_FromPeerList(t *testing.T) {
	a := NewApp()
	a.state = StatePublicRoom

	a = a.handleEsc()

	if a.state != StatePeerList {
		t.Errorf("expected state PeerList, got %d", a.state)
	}
}

func TestApp_HandleKey_Q(t *testing.T) {
	a := NewApp()
	a = a.handleKey(tea.KeyPressMsg{Code: 'q'})

	if a.state != StatePeerList {
		t.Errorf("expected state unchanged, got %d", a.state)
	}
}

func TestApp_AddPeer(t *testing.T) {
	a := NewApp()
	a.AddPeer(Peer{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"})

	if len(a.peers) != 1 {
		t.Fatalf("expected 1 peer, got %d", len(a.peers))
	}
	if a.peers[0].DisplayName != "Alice" {
		t.Errorf("expected Alice, got %s", a.peers[0].DisplayName)
	}
}

func TestApp_RemovePeer(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1", DisplayName: "Alice"}, {ID: "p2", DisplayName: "Bob"}}
	a.selectedPeer = 1

	a.RemovePeer("p1")

	if len(a.peers) != 1 {
		t.Fatalf("expected 1 peer, got %d", len(a.peers))
	}
	if a.peers[0].ID != "p2" {
		t.Errorf("expected peer p2, got %s", a.peers[0].ID)
	}
}

func TestApp_RemovePeer_SelectedAtEnd(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1"}, {ID: "p2"}}
	a.selectedPeer = 1

	a.RemovePeer("p2")

	if a.selectedPeer != 0 {
		t.Errorf("expected selectedPeer 0 after removing last peer, got %d", a.selectedPeer)
	}
}

func TestApp_SetConnectionStatus(t *testing.T) {
	a := NewApp()
	a.SetConnectionStatus(StatusConnected)
	if a.connectionStatus != StatusConnected {
		t.Error("expected StatusConnected")
	}
	a.SetConnectionStatus(StatusReconnecting)
	if a.connectionStatus != StatusReconnecting {
		t.Error("expected StatusReconnecting")
	}
}

func TestApp_SetTransfer(t *testing.T) {
	a := NewApp()
	a.SetTransfer(&TransferState{
		PeerName:  "Alice",
		FileName:  "test.pdf",
		TotalSize: 1024,
		Direction: DirSend,
	})
	if a.state != StateTransferProgress {
		t.Errorf("expected StateTransferProgress, got %d", a.state)
	}
	if a.transfer.FileName != "test.pdf" {
		t.Errorf("expected test.pdf, got %s", a.transfer.FileName)
	}
}

func TestApp_SetPairing(t *testing.T) {
	a := NewApp()
	a.SetPairing(&PairingState{PairKey: "123456"})
	if a.state != StatePairing {
		t.Errorf("expected StatePairing, got %d", a.state)
	}
	if a.pairing.PairKey != "123456" {
		t.Errorf("expected 123456, got %s", a.pairing.PairKey)
	}
}

func TestApp_SetPublicRoomModeCreate(t *testing.T) {
	a := NewApp()
	a.SetPublicRoomMode(ModeCreate, "")
	if a.state != StatePublicRoom {
		t.Errorf("expected StatePublicRoom, got %d", a.state)
	}
	if a.publicRoomMode != ModeCreate {
		t.Errorf("expected ModeCreate, got %d", a.publicRoomMode)
	}
}

func TestApp_SetPublicRoomModeJoin(t *testing.T) {
	a := NewApp()
	a.SetPublicRoomMode(ModeJoin, "abc12")
	if a.publicRoomCode != "abc12" {
		t.Errorf("expected abc12, got %s", a.publicRoomCode)
	}
}

func TestApp_AddMessage(t *testing.T) {
	a := NewApp()
	a.AddMessage(RoleInfo, "Hello %s", "world")

	if len(a.messageLog) != 1 {
		t.Fatalf("expected 1 message, got %d", len(a.messageLog))
	}
	if a.messageLog[0].Text != "Hello world" {
		t.Errorf("expected 'Hello world', got %s", a.messageLog[0].Text)
	}
	if a.messageLog[0].Role != RoleInfo {
		t.Errorf("expected RoleInfo, got %d", a.messageLog[0].Role)
	}
}

func TestRenderPeerLine_Selected(t *testing.T) {
	line := renderPeerLine(Peer{DisplayName: "Alice", DeviceName: "Mac", RTCSupported: true}, true)
	if line != "▸ Alice (Mac) [WebRTC]" {
		t.Errorf("expected '▸ Alice (Mac) [WebRTC]', got %q", line)
	}
}

func TestRenderPeerLine_NotSelected(t *testing.T) {
	line := renderPeerLine(Peer{DisplayName: "Bob", DeviceName: "PC", RTCSupported: false}, false)
	if line != "  Bob (PC)" {
		t.Errorf("expected '  Bob (PC)', got %q", line)
	}
}

func TestRenderPeerLine_EmptyDisplayName(t *testing.T) {
	line := renderPeerLine(Peer{DisplayName: "", DeviceName: "Device"}, false)
	if line != "  Unknown (Device)" {
		t.Errorf("expected '  Unknown (Device)', got %q", line)
	}
}

func TestTruncate(t *testing.T) {
	if truncate("hello", 10) != "hello" {
		t.Error("should not truncate short strings")
	}
	result := truncate("this is a very long filename", 10)
	if len(result) != 10 {
		t.Errorf("expected length 10, got %d: %s", len(result), result)
	}
	if result[len(result)-3:] != "..." {
		t.Errorf("expected trailing ..., got %s", result)
	}
}

func TestSizeSuffix(t *testing.T) {
	if sizeSuffix(512) != "512B" {
		t.Errorf("expected 512B, got %s", sizeSuffix(512))
	}
	if sizeSuffix(1024) != "1.0KB" {
		t.Errorf("expected 1.0KB, got %s", sizeSuffix(1024))
	}
	if sizeSuffix(1024*1024) != "1.0MB" {
		t.Errorf("expected 1.0MB, got %s", sizeSuffix(1024*1024))
	}
	if sizeSuffix(1024*1024*1024) != "1.0GB" {
		t.Errorf("expected 1.0GB, got %s", sizeSuffix(1024*1024*1024))
	}
}

func TestDirSymbol(t *testing.T) {
	if dirSymbol(DirSend) != " →" {
		t.Errorf("expected ' →', got %q", dirSymbol(DirSend))
	}
	if dirSymbol(DirRecv) != " ←" {
		t.Errorf("expected ' ←', got %q", dirSymbol(DirRecv))
	}
}

func TestRenderProgressBar(t *testing.T) {
	bar := renderProgressBar(0)
	if len(bar) == 0 {
		t.Error("expected non-empty bar")
	}
	if !strings.Contains(bar, "├") || !strings.Contains(bar, "┤") {
		t.Errorf("expected bar with box chars, got %q", bar)
	}
	bar = renderProgressBar(1)
	if len(bar) == 0 {
		t.Error("expected non-empty full bar")
	}
	bar = renderProgressBar(0.5)
	if len(bar) == 0 {
		t.Error("expected non-empty half bar")
	}
}

func TestPadLine(t *testing.T) {
	result := padLine("hello", 10)
	if len(result) != 10 {
		t.Errorf("expected length 10, got %d", len(result))
	}
	result = padLine("hello world", 10)
	if len(result) != 11 {
		t.Errorf("expected length 11 (no padding), got %d", len(result))
	}
}

func TestApp_Update_WindowSize(t *testing.T) {
	a := NewApp()
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if !a.ready {
		t.Error("expected ready=true after WindowSizeMsg")
	}
	if a.width != 80 {
		t.Errorf("expected width 80, got %d", a.width)
	}
	if a.height != 24 {
		t.Errorf("expected height 24, got %d", a.height)
	}
}

func TestApp_Update_InitReturnsNil(t *testing.T) {
	a := NewApp()
	_, err := a.Update(nil)
	if err != nil {
		t.Fatalf("Update with nil should return nil error: %v", err)
	}
}

func TestApp_HandleKey_CharacterInput(t *testing.T) {
	a := NewApp()
	a.showInput = true
	a.input = "ab"

	a = a.handleKey(tea.KeyPressMsg{Code: 'c'})

	if a.input != "abc" {
		t.Errorf("expected 'abc', got %q", a.input)
	}
}

func TestApp_HandleKey_Escape_FromPairing(t *testing.T) {
	a := NewApp()
	a.state = StatePairing
	a.pairing = &PairingState{PairKey: "123456"}

	a = a.handleEsc()

	if a.state != StatePeerList {
		t.Errorf("expected StatePeerList after Escape from pairing, got %d", a.state)
	}
}

func TestApp_HandleEnter_PublicRoomWithCode(t *testing.T) {
	a := NewApp()
	a.state = StatePublicRoom
	a.publicRoomCode = "abc12"

	a = a.handleEnter()

	if a.publicRoomCode != "" {
		t.Errorf("expected publicRoomCode cleared, got %q", a.publicRoomCode)
	}
}

func TestApp_HandleKey_Up_NoStateChange(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1"}}
	a.selectedPeer = 0
	a.state = StatePeerList

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.state != StatePeerList {
		t.Errorf("expected state unchanged, got %d", a.state)
	}
}

func TestApp_HandleKey_Down_NoStateChange(t *testing.T) {
	a := NewApp()
	a.peers = []Peer{{ID: "p1"}}
	a.selectedPeer = 0
	a.state = StatePeerList

	a = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.state != StatePeerList {
		t.Errorf("expected state unchanged, got %d", a.state)
	}
}

// === Status Line Tests (Task 8.1) ===

func TestViewStatusLine_ConnectedNotInRoom(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "TestUser"
	a.statusLine.Connection = StatusConnected
	a.statusLine.Discovery = DiscoveryIP

	result := a.viewStatusLine()
	if result == "" {
		t.Fatal("expected non-empty status line")
	}
	if !strings.Contains(result, "TestUser") {
		t.Errorf("expected 'TestUser' in status line, got %q", result)
	}
	if !strings.Contains(result, "[JOIN...]") {
		t.Errorf("expected '[JOIN...]' in status line, got %q", result)
	}
}

func TestViewStatusLine_ConnectedInPublicRoom(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "TestUser"
	a.statusLine.Connection = StatusConnected
	a.statusLine.Discovery = DiscoveryPublicRoom
	a.statusLine.PublicRoomCode = "abc12"

	result := a.viewStatusLine()
	if !strings.Contains(result, "Visible in room ABC12") {
		t.Errorf("expected 'Visible in room ABC12' in status line, got %q", result)
	}
}

func TestViewStatusLine_Disconnected(t *testing.T) {
	a := NewApp()
	a.statusLine.Connection = StatusDisconnected

	result := a.viewStatusLine()
	if !strings.Contains(result, "Disconnected") {
		t.Errorf("expected 'Disconnected' in status line, got %q", result)
	}
}

func TestViewStatusLine_Connecting(t *testing.T) {
	a := NewApp()
	a.statusLine.Connection = StatusConnecting

	result := a.viewStatusLine()
	if !strings.Contains(result, "Connecting") {
		t.Errorf("expected 'Connecting' in status line, got %q", result)
	}
}

func TestViewStatusLine_EmptyDisplayName(t *testing.T) {
	a := NewApp()
	a.statusLine.Connection = StatusConnected

	result := a.viewStatusLine()
	if !strings.Contains(result, "Unknown") {
		t.Errorf("expected 'Unknown' for empty display name, got %q", result)
	}
}

func TestViewStatusLine_Truncation(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "ThisIsAVeryLongDisplayNameThatShouldBeTruncated"
	a.statusLine.Connection = StatusConnected

	result := a.viewStatusLine()
	if len(result) > 80 {
		t.Errorf("status line too long: %d chars", len(result))
	}
	if !strings.Contains(result, "...") {
		t.Error("expected truncated display name with ...")
	}
}

func TestViewStatusLine_EditMode(t *testing.T) {
	a := NewApp()
	a.statusLine.EditMode = true
	a.input = "new"

	result := a.viewStatusLine()
	if !strings.Contains(result, "> new_") {
		t.Errorf("expected '> new_' in edit mode, got %q", result)
	}
}

// === Display Name Validation Tests (Task 8.2) ===

func TestHandleDisplayNameEnter_Valid(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "OldName"
	a.input = "NewName"
	a.statusLine.EditMode = true

	a = a.handleDisplayNameEnter()

	if a.statusLine.DisplayName != "NewName" {
		t.Errorf("expected 'NewName', got %q", a.statusLine.DisplayName)
	}
	if a.statusLine.EditMode {
		t.Error("expected edit mode to be false after confirm")
	}
	if a.input != "" {
		t.Errorf("expected input cleared, got %q", a.input)
	}
}

func TestHandleDisplayNameEnter_Empty(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "OldName"
	a.input = ""
	a.statusLine.EditMode = true

	a = a.handleDisplayNameEnter()

	if a.statusLine.DisplayName != "OldName" {
		t.Errorf("expected no change, got %q", a.statusLine.DisplayName)
	}
	if a.statusLine.EditMode {
		t.Error("expected edit mode to be false after empty rejection")
	}
	if len(a.messageLog) != 1 || a.messageLog[0].Role != RoleError {
		t.Error("expected error message for empty name")
	}
}

func TestHandleDisplayNameEnter_WhitespaceOnly(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "OldName"
	a.input = "   "
	a.statusLine.EditMode = true

	a = a.handleDisplayNameEnter()

	if a.statusLine.DisplayName != "OldName" {
		t.Errorf("expected no change for whitespace, got %q", a.statusLine.DisplayName)
	}
}

func TestHandleDisplayNameEsc(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "OldName"
	a.input = "NewName"
	a.statusLine.EditMode = true

	a = a.handleDisplayNameEsc()

	if a.statusLine.DisplayName != "OldName" {
		t.Errorf("expected no change after escape, got %q", a.statusLine.DisplayName)
	}
	if a.input != "" {
		t.Error("expected input cleared after escape")
	}
	if a.statusLine.EditMode {
		t.Error("expected edit mode to be false after escape")
	}
}

// === StatusLineState Field Update Tests (Task 8.3) ===

func TestSetConnectionStatus_UpdatesStatusLine(t *testing.T) {
	a := NewApp()
	a.SetConnectionStatus(StatusConnected)
	if a.statusLine.Connection != StatusConnected {
		t.Error("expected statusLine.Connection to be StatusConnected")
	}
}

func TestDisplayNameMsg_HandlesMessage(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = ""
	a.statusLine.DeviceName = ""

	msg := DisplayNameMsg{DisplayName: "TestUser", DeviceName: "MacBook"}
	_, err := a.Update(msg)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.statusLine.DisplayName != "TestUser" {
		t.Errorf("expected 'TestUser', got %q", a.statusLine.DisplayName)
	}
	if a.statusLine.DeviceName != "MacBook" {
		t.Errorf("expected 'MacBook', got %q", a.statusLine.DeviceName)
	}
	if a.selfDisplayName != "TestUser" {
		t.Errorf("expected selfDisplayName 'TestUser', got %q", a.selfDisplayName)
	}
}

func TestDisplayNameChangedMsg_HandlesMessage(t *testing.T) {
	a := NewApp()
	a.statusLine.DisplayName = "OldName"

	msg := DisplayNameChangedMsg{DisplayName: "NewName"}
	_, err := a.Update(msg)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.statusLine.DisplayName != "NewName" {
		t.Errorf("expected 'NewName', got %q", a.statusLine.DisplayName)
	}
}

func TestPublicRoomMsg_RoomCreated_UpdatesStatusLine(t *testing.T) {
	a := NewApp()
	a.statusLine.PublicRoomCode = ""
	a.statusLine.Discovery = DiscoveryIP

	msg := PublicRoomMsg{
		RoomCreated: &RoomCreatedMsg{RoomCode: "xyz99"},
	}
	_, err := a.Update(msg)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.statusLine.PublicRoomCode != "xyz99" {
		t.Errorf("expected 'xyz99', got %q", a.statusLine.PublicRoomCode)
	}
	if a.statusLine.Discovery != DiscoveryPublicRoom {
		t.Error("expected DiscoveryPublicRoom")
	}
}

func TestPublicRoomMsg_RoomLeft_UpdatesStatusLine(t *testing.T) {
	a := NewApp()
	a.statusLine.PublicRoomCode = "abc12"
	a.statusLine.Discovery = DiscoveryPublicRoom

	msg := PublicRoomMsg{
		RoomLeft: &RoomLeftMsg{},
	}
	_, err := a.Update(msg)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.statusLine.PublicRoomCode != "" {
		t.Errorf("expected empty PublicRoomCode, got %q", a.statusLine.PublicRoomCode)
	}
	if a.statusLine.Discovery != DiscoveryIP {
		t.Error("expected DiscoveryIP after room left")
	}
}

func TestShowRoomPopover(t *testing.T) {
	a := NewApp()
	a.showRoomPopover()

	if !a.popoverVisible {
		t.Error("expected popoverVisible to be true")
	}
	if a.roomPopover == nil {
		t.Error("expected roomPopover to be initialized")
	}
}

func TestHideRoomPopover(t *testing.T) {
	a := NewApp()
	a.showRoomPopover()
	a.hideRoomPopover()

	if a.popoverVisible {
		t.Error("expected popoverVisible to be false after hide")
	}
}

func TestNewApp_InitializesStatusLine(t *testing.T) {
	a := NewApp()
	if a.statusLine.Connection != StatusDisconnected {
		t.Errorf("expected StatusDisconnected, got %d", a.statusLine.Connection)
	}
	if a.statusLine.Discovery != DiscoveryNone {
		t.Errorf("expected DiscoveryNone, got %d", a.statusLine.Discovery)
	}
	if a.popoverVisible {
		t.Error("expected popoverVisible to be false")
	}
}

// === Integration Test (Task 8.4) ===

func TestJoinCreateRoomCloseFlow(t *testing.T) {
	a := NewApp()
	a.statusLine.Connection = StatusConnected
	a.statusLine.Discovery = DiscoveryIP

	// Step 1: Show popover (simulates clicking [JOIN...])
	a.showRoomPopover()
	if !a.popoverVisible {
		t.Fatal("expected popover visible after show")
	}

	// Step 2: Simulate room created event (auto-create on JOIN...)
	msg := PublicRoomMsg{
		RoomCreated: &RoomCreatedMsg{RoomCode: "ABCDE"},
	}
	_, err := a.Update(msg)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.statusLine.PublicRoomCode != "ABCDE" {
		t.Errorf("expected room code ABCDE, got %q", a.statusLine.PublicRoomCode)
	}
	if a.statusLine.Discovery != DiscoveryPublicRoom {
		t.Error("expected DiscoveryPublicRoom")
	}

	// Step 3: Close popover (should stay in room)
	a.hideRoomPopover()
	if a.popoverVisible {
		t.Error("expected popover to be hidden")
	}
	// Room code should still be set
	if a.statusLine.PublicRoomCode != "ABCDE" {
		t.Errorf("expected room code ABCDE after close, got %q", a.statusLine.PublicRoomCode)
	}

	// Step 4: Leave room
	msg = PublicRoomMsg{
		RoomLeft: &RoomLeftMsg{},
	}
	_, err = a.Update(msg)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.statusLine.PublicRoomCode != "" {
		t.Errorf("expected empty room code after leave, got %q", a.statusLine.PublicRoomCode)
	}
	if a.statusLine.Discovery != DiscoveryIP {
		t.Error("expected DiscoveryIP after leave")
	}
}
