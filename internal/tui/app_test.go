package tui

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestApp_HandleKey_UpInPeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "Peer1"}, {ID: "p2", DisplayName: "Peer2"}}, "ip", "10.0.0.1")
	a.peerList.SelectNext() // select index 1

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0, got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_DownInPeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "Peer1"}, {ID: "p2", DisplayName: "Peer2"}}, "ip", "10.0.0.1")

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.peerList.SelectedIndex() != 1 {
		t.Errorf("expected selectedPeer 1, got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Up_WrapAround(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}, "ip", "10.0.0.1")

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.peerList.SelectedIndex() != 2 {
		t.Errorf("expected selectedPeer 2 (wrap around), got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Down_WrapAround(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}, "ip", "10.0.0.1")
	a.peerList.SelectIndex(2) // start at last

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0 (wrap around), got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Up_NoPeers(t *testing.T) {
	a := NewApp()

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0 (no peers), got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Down_NoPeers(t *testing.T) {
	a := NewApp()

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0 (no peers), got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Up_NotInPeerList(t *testing.T) {
	a := NewApp()
	a.state = StatePairing
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}}, "ip", "10.0.0.1")

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0 (not in peer list state), got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Enter_PeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "TestPeer", DeviceName: "TestDevice"}}, "ip", "10.0.0.1")

	a, _ = a.handleEnter()

	if a.state != StateFilePicker {
		t.Errorf("expected StateFilePicker, got %d", a.state)
	}
	if a.filePicker == nil {
		t.Fatal("expected filePicker to be set")
	}
}

func TestApp_HandleKey_Enter_EmptyPeerList(t *testing.T) {
	a := NewApp()

	a, _ = a.handleEnter()

	if len(a.messageLog) != 0 {
		t.Errorf("expected 0 messages for empty peer list, got %d", len(a.messageLog))
	}
}

func TestApp_HandleKey_Esc_FromInput(t *testing.T) {
	a := NewApp()
	a.showInput = true
	a.input = "test"

	a, _ = a.handleEsc()

	if a.showInput {
		t.Error("expected showInput to be false after Escape")
	}
	if a.input != "" {
		t.Errorf("expected input to be cleared, got %q", a.input)
	}
}

func TestApp_HandleKey_Esc_FromPeerList(t *testing.T) {
	a := NewApp()
	a.state = StatePairing

	a, _ = a.handleEsc()

	if a.state != StatePeerList {
		t.Errorf("expected state PeerList, got %d", a.state)
	}
}

func TestApp_HandleKey_Q_ReturnsQuitCommand(t *testing.T) {
	a := NewApp()

	_, cmd := a.handleKey(tea.KeyPressMsg{Code: 'q'})
	if cmd == nil {
		t.Fatal("expected quit command for q key")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg, got %T", msg)
	}
}

func TestApp_HandleKey_CtrlC_ReturnsQuitCommand(t *testing.T) {
	a := NewApp()

	_, cmd := a.handleKey(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("expected quit command for ctrl+c")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg, got %T", msg)
	}
}

func TestApp_AddPeer(t *testing.T) {
	a := NewApp()
	a.AddPeer(Peer{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"})

	if a.peerList.Len() != 1 {
		t.Fatalf("expected 1 peer, got %d", a.peerList.Len())
	}
	if a.peerList.Peers()[0].DisplayName != "Alice" {
		t.Errorf("expected Alice, got %s", a.peerList.Peers()[0].DisplayName)
	}
}

func TestApp_RemovePeerFromRoom(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "Alice"}, {ID: "p2", DisplayName: "Bob"}}, "ip", "10.0.0.1")
	a.peerList.SelectNext() // select Bob

	a.RemovePeerFromRoom("p1", "ip")

	if a.peerList.Len() != 1 {
		t.Fatalf("expected 1 peer, got %d", a.peerList.Len())
	}
	if a.peerList.Peers()[0].ID != "p2" {
		t.Errorf("expected peer p2, got %s", a.peerList.Peers()[0].ID)
	}
}

func TestApp_RemovePeerFromRoom_SelectedAtEnd(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}, {ID: "p2"}}, "ip", "10.0.0.1")
	a.peerList.SelectNext() // select index 1

	a.RemovePeerFromRoom("p2", "ip")

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0 after removing last peer, got %d", a.peerList.SelectedIndex())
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

func TestApp_SetPublicRoomModeCreate(t *testing.T) {
	a := NewApp()
	a.SetPublicRoomMode(ModeCreate, "")
	if !a.popoverVisible() {
		t.Error("expected popover to be visible after SetPublicRoomMode")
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

	// AddMessage sends through msgCh; drain and process like Update does.
	msg := <-a.msgCh
	a.handleChannelMsg(msg)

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

func TestApp_AddMessage_TrimsOldMessages(t *testing.T) {
	a := NewApp()

	// Fill beyond the cap.
	for i := range maxMessageLog + 50 {
		a.addMessage(RoleInfo, "msg %d", i)
	}

	if len(a.messageLog) != maxMessageLog {
		t.Fatalf("expected %d messages, got %d", maxMessageLog, len(a.messageLog))
	}

	// Oldest retained message should be #50 (0-indexed).
	if a.messageLog[0].Text != "msg 50" {
		t.Errorf("expected first message 'msg 50', got %q", a.messageLog[0].Text)
	}
}

func TestRenderPeerLine_Selected(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	line := pl.renderPeerLine(Peer{DisplayName: "Alice", DeviceName: "Mac", RTCSupported: true}, true)
	for _, want := range []string{"▸", "Alice", "Mac", "⚡"} {
		if !containsText(line, want) {
			t.Errorf("expected %q in selected peer line, got %q", want, line)
		}
	}
}

func TestRenderPeerLine_NotSelected(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	line := pl.renderPeerLine(Peer{DisplayName: "Bob", DeviceName: "PC", RTCSupported: false}, false)
	for _, want := range []string{"Bob", "PC"} {
		if !containsText(line, want) {
			t.Errorf("expected %q in unselected peer line, got %q", want, line)
		}
	}
	if containsText(line, "▸") {
		t.Errorf("did not expect selection marker in unselected peer line")
	}
	if containsText(line, "⚡") {
		t.Errorf("did not expect RTC indicator when RTCSupported is false")
	}
}

func TestRenderPeerLine_EmptyDisplayName(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	line := pl.renderPeerLine(Peer{DisplayName: "", DeviceName: "Device"}, false)
	if !containsText(line, "Unknown") {
		t.Errorf("expected 'Unknown' for empty display name, got %q", line)
	}
}

func TestTruncate(t *testing.T) {
	if truncate("hello", 10) != "hello" {
		t.Error("should not truncate short strings")
	}
	result := truncate("this is a very long filename", 10)
	if lipgloss.Width(result) > 10 {
		t.Errorf("expected visual width <= 10, got %d: %s", lipgloss.Width(result), result)
	}
	if !strings.HasSuffix(result, "...") {
		t.Errorf("expected trailing ..., got %s", result)
	}

	// Multi-byte UTF-8: truncation must not split characters and must
	// respect visual width (CJK characters are 2 cells wide).
	multibyte := "日本語のファイル名テスト" // 12 runes, each 2 cells wide
	got := truncate(multibyte, 8)
	if lipgloss.Width(got) > 8 {
		t.Errorf("expected visual width <= 8, got %d: %s", lipgloss.Width(got), got)
	}
	if !utf8.ValidString(got) {
		t.Errorf("truncated multi-byte string is not valid UTF-8: %q", got)
	}
	if !strings.HasSuffix(got, "...") {
		t.Errorf("expected trailing ..., got %s", got)
	}

	// Edge cases: max < 4 should not panic and should hard-truncate.
	if truncate("hello", 0) != "" {
		t.Error("max=0 should return empty string")
	}
	if truncate("hello", 1) != "h" {
		t.Errorf("max=1 should return first char, got %q", truncate("hello", 1))
	}
	if truncate("hello", 2) != "he" {
		t.Errorf("max=2 should return first 2 chars, got %q", truncate("hello", 2))
	}
	if truncate("hello", 3) != "hel" {
		t.Errorf("max=3 should return first 3 chars, got %q", truncate("hello", 3))
	}
	// max=4 should use ellipsis.
	if truncate("hello", 4) != "h..." {
		t.Errorf("max=4 should use ellipsis, got %q", truncate("hello", 4))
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

func TestApp_Update_WindowSize(t *testing.T) {
	a := NewApp()
	model, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	a = model.(*App)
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
	model, err := a.Update(nil)
	if err != nil {
		t.Fatalf("Update with nil should return nil error: %v", err)
	}
	_ = model
}

func TestApp_HandleKey_CharacterInput(t *testing.T) {
	a := NewApp()
	a.showInput = true
	a.input = "ab"

	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'c'})

	if a.input != "abc" {
		t.Errorf("expected 'abc', got %q", a.input)
	}
}

func TestApp_HandleKey_Escape_FromPairing(t *testing.T) {
	a := NewApp()
	a.state = StatePairing

	a, _ = a.handleEsc()

	if a.state != StatePeerList {
		t.Errorf("expected StatePeerList after Escape from pairing, got %d", a.state)
	}
}

func TestApp_HandleKey_Up_NoStateChange(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}}, "ip", "10.0.0.1")
	a.state = StatePeerList

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.state != StatePeerList {
		t.Errorf("expected state unchanged, got %d", a.state)
	}
}

func TestApp_HandleKey_Down_NoStateChange(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}}, "ip", "10.0.0.1")
	a.state = StatePeerList

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.state != StatePeerList {
		t.Errorf("expected state unchanged, got %d", a.state)
	}
}

// === Status Line Tests (Task 8.1) ===

func TestViewStatusLine_ConnectedNotInRoom(t *testing.T) {
	a := NewApp()
	a.statusLine.displayName = "TestUser"
	a.statusLine.connection = StatusConnected
	a.statusLine.discovery = DiscoveryIP

	result := a.viewStatusLine()
	if result == "" {
		t.Fatal("expected non-empty status line")
	}
	if !strings.Contains(result, "TestUser") {
		t.Errorf("expected 'TestUser' in status line, got %q", result)
	}
}

func TestViewStatusLine_ConnectedInPublicRoom(t *testing.T) {
	a := NewApp()
	a.statusLine.displayName = "TestUser"
	a.statusLine.connection = StatusConnected
	a.statusLine.discovery = DiscoveryPublicRoom
	a.statusLine.publicRoomCode = "abc12"

	result := a.viewStatusLine()
	if !strings.Contains(result, "in room ABC12") {
		t.Errorf("expected 'in room ABC12' in status line, got %q", result)
	}
}

func TestViewStatusLine_Disconnected(t *testing.T) {
	a := NewApp()
	a.statusLine.connection = StatusDisconnected

	result := a.viewStatusLine()
	if !strings.Contains(result, "Disconnected") {
		t.Errorf("expected 'Disconnected' in status line, got %q", result)
	}
}

func TestViewStatusLine_Connecting(t *testing.T) {
	a := NewApp()
	a.statusLine.connection = StatusConnecting

	result := a.viewStatusLine()
	if !strings.Contains(result, "Connecting") {
		t.Errorf("expected 'Connecting' in status line, got %q", result)
	}
}

func TestViewStatusLine_EmptyDisplayName(t *testing.T) {
	a := NewApp()
	a.statusLine.connection = StatusConnected

	result := a.viewStatusLine()
	if !strings.Contains(result, "Unknown") {
		t.Errorf("expected 'Unknown' for empty display name, got %q", result)
	}
}

func TestViewStatusLine_Truncation(t *testing.T) {
	a := NewApp()
	a.statusLine.displayName = "ThisIsAVeryLongDisplayNameThatShouldBeTruncated"
	a.statusLine.connection = StatusConnected

	result := a.viewStatusLine()
	lines := strings.SplitN(result, "\n", 2)
	if len([]rune(lines[0])) > 40 {
		t.Errorf("identity line too long: %d runes", len([]rune(lines[0])))
	}
	if !strings.Contains(lines[0], "...") {
		t.Error("expected truncated display name with ...")
	}
}

func TestViewStatusLine_EditMode(t *testing.T) {
	a := NewApp()
	a.statusLine.SetEditMode(true)
	a.statusLine.editInput.SetValue("new")

	result := a.viewStatusLine()
	if !strings.Contains(result, "> new_") {
		t.Errorf("expected '> new_' in edit mode, got %q", result)
	}
}

// === Display Name Validation Tests (Task 8.2) ===

func TestHandleDisplayNameEnter_Valid(t *testing.T) {
	a := NewApp()
	a.statusLine.SetDisplayName("OldName")
	a.statusLine.SetEditMode(true)
	// Type "NewName" into the edit buffer via HandleKeyPress.
	for _, ch := range "NewName" {
		a.statusLine.HandleKeyPress(tea.KeyPressMsg{Code: ch})
	}

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})

	if a.statusLine.displayName != "NewName" {
		t.Errorf("expected 'NewName', got %q", a.statusLine.displayName)
	}
	if a.statusLine.editMode {
		t.Error("expected edit mode to be false after confirm")
	}
}

func TestHandleDisplayNameEnter_Empty(t *testing.T) {
	a := NewApp()
	a.statusLine.SetDisplayName("OldName")
	a.statusLine.SetEditMode(true)
	// Don't type anything, just press enter.

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})

	if a.statusLine.displayName != "OldName" {
		t.Errorf("expected no change, got %q", a.statusLine.displayName)
	}
	if a.statusLine.editMode {
		t.Error("expected edit mode to be false after empty rejection")
	}
	if len(a.messageLog) != 1 || a.messageLog[0].Role != RoleError {
		t.Error("expected error message for empty name")
	}
}

func TestHandleDisplayNameEnter_WhitespaceOnly(t *testing.T) {
	a := NewApp()
	a.statusLine.SetDisplayName("OldName")
	a.statusLine.SetEditMode(true)
	// Type spaces into the edit buffer.
	for _, ch := range "   " {
		a.statusLine.HandleKeyPress(tea.KeyPressMsg{Code: ch})
	}

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})

	if a.statusLine.displayName != "OldName" {
		t.Errorf("expected no change for whitespace, got %q", a.statusLine.displayName)
	}
}

func TestHandleDisplayNameEsc(t *testing.T) {
	a := NewApp()
	a.statusLine.SetDisplayName("OldName")
	a.statusLine.SetEditMode(true)
	// Type "NewName" into the edit buffer.
	for _, ch := range "NewName" {
		a.statusLine.HandleKeyPress(tea.KeyPressMsg{Code: ch})
	}

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})

	if a.statusLine.displayName != "OldName" {
		t.Errorf("expected no change after escape, got %q", a.statusLine.displayName)
	}
	if a.statusLine.EditBuffer() != "" {
		t.Error("expected edit buffer cleared after escape")
	}
	if a.statusLine.editMode {
		t.Error("expected edit mode to be false after escape")
	}
}

// === StatusLineState Field Update Tests (Task 8.3) ===

func TestSetConnectionStatus_UpdatesStatusLine(t *testing.T) {
	a := NewApp()
	a.SetConnectionStatus(StatusConnected)
	if a.statusLine.connection != StatusConnected {
		t.Error("expected statusLine.Connection to be StatusConnected")
	}
}

func TestDisplayNameMsg_HandlesMessage(t *testing.T) {
	a := NewApp()
	a.statusLine.displayName = ""
	a.statusLine.deviceName = ""

	msg := DisplayNameMsg{DisplayName: "TestUser", DeviceName: "MacBook"}
	model, _ := a.Update(msg)
	a = model.(*App)
	if a.statusLine.displayName != "TestUser" {
		t.Errorf("expected 'TestUser', got %q", a.statusLine.displayName)
	}
	if a.statusLine.deviceName != "MacBook" {
		t.Errorf("expected 'MacBook', got %q", a.statusLine.deviceName)
	}
	if a.selfDisplayName != "TestUser" {
		t.Errorf("expected selfDisplayName 'TestUser', got %q", a.selfDisplayName)
	}
}

func TestDisplayNameChangedMsg_HandlesMessage(t *testing.T) {
	a := NewApp()
	a.statusLine.displayName = "OldName"

	msg := DisplayNameChangedMsg{DisplayName: "NewName"}
	model, _ := a.Update(msg)
	a = model.(*App)
	if a.statusLine.displayName != "NewName" {
		t.Errorf("expected 'NewName', got %q", a.statusLine.displayName)
	}
}

func TestPublicRoomMsg_RoomCreated_UpdatesStatusLine(t *testing.T) {
	a := NewApp()
	a.statusLine.publicRoomCode = ""
	a.statusLine.discovery = DiscoveryIP

	msg := PublicRoomMsg{
		RoomCreated: &RoomCreatedMsg{RoomCode: "xyz99"},
	}
	model, _ := a.Update(msg)
	a = model.(*App)
	if a.statusLine.publicRoomCode != "xyz99" {
		t.Errorf("expected 'xyz99', got %q", a.statusLine.publicRoomCode)
	}
	if a.statusLine.discovery != DiscoveryPublicRoom {
		t.Error("expected DiscoveryPublicRoom")
	}
}

func TestPublicRoomMsg_RoomLeft_UpdatesStatusLine(t *testing.T) {
	a := NewApp()
	a.statusLine.publicRoomCode = "abc12"
	a.statusLine.discovery = DiscoveryPublicRoom

	msg := PublicRoomMsg{
		RoomLeft: &RoomLeftMsg{},
	}
	model, _ := a.Update(msg)
	a = model.(*App)
	if a.statusLine.publicRoomCode != "" {
		t.Errorf("expected empty PublicRoomCode, got %q", a.statusLine.publicRoomCode)
	}
	if a.statusLine.discovery != DiscoveryIP {
		t.Error("expected DiscoveryIP after room left")
	}
}

func TestShowRoomPopover(t *testing.T) {
	a := NewApp()
	a.showRoomPopover()

	if !a.popoverVisible() {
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

	if a.popoverVisible() {
		t.Error("expected popoverVisible to be false after hide")
	}
}

func TestNewApp_InitializesStatusLine(t *testing.T) {
	a := NewApp()
	if a.statusLine.connection != StatusDisconnected {
		t.Errorf("expected StatusDisconnected, got %d", a.statusLine.connection)
	}
	if a.statusLine.discovery != DiscoveryNone {
		t.Errorf("expected DiscoveryNone, got %d", a.statusLine.discovery)
	}
	if a.popoverVisible() {
		t.Error("expected popoverVisible to be false")
	}
}

// === Key delegation tests ===

func TestApp_HandleKey_J_OpensPopover(t *testing.T) {
	a := NewApp()
	if a.popoverVisible() {
		t.Fatal("expected popover not visible initially")
	}

	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'j'})

	if !a.popoverVisible() {
		t.Error("expected popoverVisible to be true after j")
	}
	if a.roomPopover == nil {
		t.Error("expected roomPopover to be initialized after j")
	}
}

func TestApp_HandleKey_J_DoesNothing_WhenPopoverVisible(t *testing.T) {
	a := NewApp()
	a.showRoomPopover()
	initialPopover := a.roomPopover

	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'j'})

	if a.roomPopover != initialPopover {
		t.Error("expected roomPopover to remain the same when j pressed while visible")
	}
}

func TestApp_HandleKey_Esc_ClosesPopover(t *testing.T) {
	a := NewApp()
	a.showRoomPopover()

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})

	if a.popoverVisible() {
		t.Error("expected popoverVisible to be false after esc when popover was visible")
	}
}

func TestApp_HandleKey_Esc_FromPublicRoom(t *testing.T) {
	a := NewApp()
	a.showRoomPopover() // open popover via overlay

	// Popover visible, esc should close it
	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if a.popoverVisible() {
		t.Error("expected popover to close after esc")
	}
}

func TestApp_Update_KeysDelegateToPublicRoom(t *testing.T) {
	a := NewApp()
	a.SetPublicRoomMode(ModeCreate, "")
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.roomPopover == nil {
		t.Fatal("expected roomPopover to be initialized")
	}

	// Keys should be delegated to roomPopover via overlay.
	// 'j' navigates the huh select down one option.
	model, err := a.Update(tea.KeyPressMsg{Code: 'j'})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	a = model.(*App)

	// Verify delegation happened by checking the popover is still open.
	if !a.popoverVisible() {
		t.Error("expected popover to remain visible after key delegation")
	}
}

func TestApp_Update_KeysDelegateToRoomPopover(t *testing.T) {
	a := NewApp()
	a.showRoomPopover()
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if a.roomPopover == nil {
		t.Fatal("expected roomPopover to be initialized")
	}

	// Keys should be delegated to roomPopover.
	// 'j' navigates the huh select down one option.
	model, err := a.Update(tea.KeyPressMsg{Code: 'j'})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	a = model.(*App)

	// Verify delegation happened by checking the popover is still open.
	if !a.popoverVisible() {
		t.Error("expected popover to remain visible after key delegation")
	}
}

// === Integration Tests ===

func TestIntegration_Quit(t *testing.T) {
	a := NewApp()
	var buf bytes.Buffer
	p := tea.NewProgram(a, tea.WithInput(&strings.Reader{}), tea.WithOutput(&buf))

	go func() {
		p.Send(tea.KeyPressMsg{Code: 'q'})
		time.Sleep(100 * time.Millisecond)
		p.Quit()
	}()

	_, err := p.Run()
	if err != nil {
		t.Fatalf("program error: %v", err)
	}
}

func TestIntegration_DisplayNameEdit(t *testing.T) {
	a := NewApp()
	a.statusLine.SetDisplayName("OldName")
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Enter edit mode.
	a.statusLine.SetEditMode(true)

	// Type new name via handleKey (which delegates to statusLine.HandleKeyPress).
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'N'})
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'e'})
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'w'})
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'N'})
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'a'})
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'm'})
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'e'})

	if a.statusLine.EditBuffer() != "NewName" {
		t.Errorf("expected editBuffer 'NewName', got %q", a.statusLine.EditBuffer())
	}

	// Confirm with enter
	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})

	if a.statusLine.displayName != "NewName" {
		t.Errorf("expected display name 'NewName', got %q", a.statusLine.displayName)
	}
	if a.statusLine.editMode {
		t.Error("expected edit mode to be false after confirm")
	}
}

func TestIntegration_PeerNavigation(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}, "ip", "10.0.0.1")

	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// down
	model, _ := a.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	a = model.(*App)
	if a.peerList.SelectedIndex() != 1 {
		t.Errorf("expected selectedPeer 1, got %d", a.peerList.SelectedIndex())
	}

	// down again
	model, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	a = model.(*App)
	if a.peerList.SelectedIndex() != 2 {
		t.Errorf("expected selectedPeer 2, got %d", a.peerList.SelectedIndex())
	}

	// up
	model, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	a = model.(*App)
	if a.peerList.SelectedIndex() != 1 {
		t.Errorf("expected selectedPeer 1, got %d", a.peerList.SelectedIndex())
	}
}

func TestIntegration_PublicRoomCreateFlow(t *testing.T) {
	a := NewApp()
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Set public room mode (opens overlay)
	a.SetPublicRoomMode(ModeCreate, "")

	// Should have a roomPopover via overlay
	if a.roomPopover == nil {
		t.Fatal("expected roomPopover to be initialized")
	}

	// Simulate room created
	model, _ := a.Update(PublicRoomMsg{
		RoomCreated: &RoomCreatedMsg{RoomCode: "ABCDE"},
	})
	a = model.(*App)

	if a.statusLine.publicRoomCode != "ABCDE" {
		t.Errorf("expected room code ABCDE, got %q", a.statusLine.publicRoomCode)
	}
	if !a.roomPopover.inRoom {
		t.Error("expected roomPopover to be in room")
	}
}

func TestIntegration_PublicRoomJoinFlow(t *testing.T) {
	a := NewApp()
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Set join mode (opens overlay)
	a.SetPublicRoomMode(ModeJoin, "")
	if a.roomPopover == nil {
		t.Fatal("expected roomPopover to be initialized")
	}

	// Type a 5-char code via overlay key events
	for _, ch := range []rune{'A', 'B', 'C', '1', '2'} {
		model, _ := a.Update(tea.KeyPressMsg{Text: string(ch)})
		a = model.(*App)
	}

	joinedCode := ""
	a.OnJoinRoom = func(code string) {
		joinedCode = code
	}

	// Navigate to Join option using tab (Close -> Create -> Join)
	model, _ := a.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	a = model.(*App)
	model, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	a = model.(*App)

	// Activate Join
	_, err = a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if joinedCode != "ABC12" {
		t.Errorf("expected OnJoinRoom called with ABC12, got %q", joinedCode)
	}
}

func TestIntegration_PopoverOpenClose(t *testing.T) {
	a := NewApp()
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if a.popoverVisible() {
		t.Fatal("expected popover not visible initially")
	}

	// Press j to open
	model, _ := a.Update(tea.KeyPressMsg{Code: 'j'})
	a = model.(*App)

	if !a.popoverVisible() {
		t.Error("expected popover visible after j")
	}
	if a.roomPopover == nil {
		t.Error("expected roomPopover to be initialized")
	}

	// Press esc to close
	model, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	a = model.(*App)

	if a.popoverVisible() {
		t.Error("expected popover to be hidden after esc")
	}
}

func TestIntegration_PopoverKeyboardNav(t *testing.T) {
	a := NewApp()
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Open popover
	model, _ := a.Update(tea.KeyPressMsg{Code: 'j'})
	a = model.(*App)

	if !a.popoverVisible() {
		t.Fatal("expected popover to be visible")
	}

	// Navigate down with 'j' key (huh Select)
	model, _ = a.Update(tea.KeyPressMsg{Code: 'j'})
	a = model.(*App)

	// Navigate down again
	model, _ = a.Update(tea.KeyPressMsg{Code: 'j'})
	a = model.(*App)

	// Popover should still be open after navigation
	if !a.popoverVisible() {
		t.Error("expected popover to remain visible during navigation")
	}
}

func TestIntegration_RoomCodeInput(t *testing.T) {
	a := NewApp()
	_, err := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	a.SetPublicRoomMode(ModeJoin, "")
	if a.roomPopover == nil {
		t.Fatal("expected roomPopover to be initialized")
	}

	// Type characters into the room code input via overlay
	for _, ch := range []rune{'X', 'Y', 'Z', '9', '9'} {
		model, _ := a.Update(tea.KeyPressMsg{Text: string(ch)})
		a = model.(*App)
	}

	code := a.roomPopover.getCode()
	if code != "XYZ99" {
		t.Errorf("expected code XYZ99, got %s", code)
	}
}

// === Join/Create Room Close Flow (existing) ===

// === Transfer wiring tests ===

func TestApp_SendFilesMsg_TransitionsToTransferProgress(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "Alice"}}, "ip", "10.0.0.1")

	var sentPeerID string
	var sentPaths []string
	a.OnSendFiles = func(peerID string, paths []string) {
		sentPeerID = peerID
		sentPaths = paths
	}

	msg := SendFilesMsg{PeerID: "p1", Paths: []string{"/tmp/test.txt"}}
	model, _ := a.Update(msg)
	a = model.(*App)

	if a.state != StateTransferProgress {
		t.Errorf("expected StateTransferProgress, got %d", a.state)
	}
	if a.transferProgress == nil {
		t.Fatal("expected transferProgress to be set")
	}
	if sentPeerID != "p1" {
		t.Errorf("expected OnSendFiles called with peer p1, got %q", sentPeerID)
	}
	if len(sentPaths) != 1 || sentPaths[0] != "/tmp/test.txt" {
		t.Errorf("expected OnSendFiles called with paths, got %v", sentPaths)
	}
}

func TestApp_TransferCompleteMsg_OpensCompletionDialog(t *testing.T) {
	a := NewApp()
	a.state = StateTransferProgress
	tp := NewTransferProgress(a.theme)
	a.transferProgress = tp

	msg := TransferCompleteMsg{
		PeerID:    "p1",
		PeerName:  "Alice",
		Direction: DirSend,
		Files:     []FileInfo{{Name: "test.txt", Size: 100}},
		SaveDir:   ".",
	}
	model, _ := a.Update(msg)
	a = model.(*App)

	if a.state != StateTransferComplete {
		t.Errorf("expected StateTransferComplete, got %d", a.state)
	}
	if a.transferComplete == nil {
		t.Fatal("expected transferComplete to be set")
	}
	if a.transferProgress != nil {
		t.Error("expected transferProgress to be nil after completion")
	}
}

func TestApp_TransferRequestMsg_OpensRequestDialog(t *testing.T) {
	a := NewApp()
	a.state = StatePeerList

	msg := TransferRequestMsg{
		PeerID:    "p1",
		PeerName:  "Alice",
		Files:     []FileInfo{{Name: "photo.jpg", Size: 5000}},
		TotalSize: 5000,
	}
	model, _ := a.Update(msg)
	a = model.(*App)

	if a.state != StateTransferRequest {
		t.Errorf("expected StateTransferRequest, got %d", a.state)
	}
	if a.transferRequest == nil {
		t.Fatal("expected transferRequest to be set")
	}
}

func TestApp_TransferFailedMsg_ShowsError(t *testing.T) {
	a := NewApp()
	tp := NewTransferProgress(a.theme)
	a.transferProgress = tp
	a.state = StateTransferProgress

	msg := TransferFailedMsg{PeerID: "p1", Error: "rejected"}
	model, _ := a.Update(msg)
	a = model.(*App)

	// Should show error in message log
	found := false
	for _, m := range a.messageLog {
		if m.Role == RoleError {
			found = true
		}
	}
	if !found {
		t.Error("expected error message in log")
	}

	// Should transition back to peer list and clear progress
	if a.state != StatePeerList {
		t.Errorf("expected StatePeerList after failure, got %d", a.state)
	}
	if a.focus != FocusPeerList {
		t.Errorf("expected FocusPeerList after failure, got %d", a.focus)
	}
	if a.transferProgress != nil {
		t.Error("expected transferProgress to be nil after failure")
	}
}

func TestApp_TransferFailed_NoDoubleCancelOnEscape(t *testing.T) {
	a := NewApp()
	cancelCount := 0
	a.OnCancelTransfer = func(peerID string) { cancelCount++ }
	tp := NewTransferProgress(a.theme)
	a.transferProgress = tp
	a.state = StateTransferProgress

	// Simulate transfer failure.
	msg := TransferFailedMsg{PeerID: "p1", Error: "connection lost"}
	model, _ := a.Update(msg)
	a = model.(*App)

	// Now pressing Escape should NOT call OnCancelTransfer because
	// we're back on StatePeerList, not StateTransferProgress.
	model, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	a = model.(*App)

	if cancelCount != 0 {
		t.Errorf("expected no cancel calls after failed transfer, got %d", cancelCount)
	}
}

func TestApp_resolvePeerName(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "Alice"}}, "ip", "10.0.0.1")

	name := a.resolvePeerName("p1")
	if name != "Alice" {
		t.Errorf("expected Alice, got %q", name)
	}

	name = a.resolvePeerName("unknown")
	if name == "" {
		t.Error("expected fallback name for unknown peer")
	}
}

func TestJoinCreateRoomCloseFlow(t *testing.T) {
	a := NewApp()
	a.statusLine.connection = StatusConnected
	a.statusLine.discovery = DiscoveryIP

	// Step 1: Show popover (simulates pressing 'j' for Room)
	a.showRoomPopover()
	if !a.popoverVisible() {
		t.Fatal("expected popover visible after show")
	}

	// Step 2: Simulate room created event
	msg := PublicRoomMsg{
		RoomCreated: &RoomCreatedMsg{RoomCode: "ABCDE"},
	}
	a.Update(msg)
	if a.statusLine.publicRoomCode != "ABCDE" {
		t.Errorf("expected room code ABCDE, got %q", a.statusLine.publicRoomCode)
	}
	if a.statusLine.discovery != DiscoveryPublicRoom {
		t.Error("expected DiscoveryPublicRoom")
	}

	// Step 3: Close popover (should stay in room)
	a.hideRoomPopover()
	if a.popoverVisible() {
		t.Error("expected popover to be hidden")
	}
	// Room code should still be set
	if a.statusLine.publicRoomCode != "ABCDE" {
		t.Errorf("expected room code ABCDE after close, got %q", a.statusLine.publicRoomCode)
	}

	// Step 4: Leave room
	msg = PublicRoomMsg{
		RoomLeft: &RoomLeftMsg{},
	}
	a.Update(msg)
	if a.statusLine.publicRoomCode != "" {
		t.Errorf("expected empty room code after leave, got %q", a.statusLine.publicRoomCode)
	}
	if a.statusLine.discovery != DiscoveryIP {
		t.Error("expected DiscoveryIP after leave")
	}
}

// === Focus gating tests ===

func TestApp_HandleKey_N_EntersEditMode(t *testing.T) {
	a := NewApp()
	a.statusLine.SetDisplayName("OldName")

	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'n'})

	if !a.statusLine.EditMode() {
		t.Error("expected edit mode to be true after pressing n")
	}
}

func TestApp_HandleKey_N_NoOpInEditMode(t *testing.T) {
	a := NewApp()
	a.statusLine.SetEditMode(true)
	// In edit mode, 'n' is typed into the buffer, not processed as a command.
	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'n'})

	if a.statusLine.EditBuffer() != "n" {
		t.Errorf("expected 'n' in edit buffer, got %q", a.statusLine.EditBuffer())
	}
}

func TestApp_HandleKey_Up_IgnoredWhenFocusNotPeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}, {ID: "p2"}}, "ip", "10.0.0.1")
	a.peerList.SelectNext() // index 1
	a.focus = FocusDialog

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.peerList.SelectedIndex() != 1 {
		t.Errorf("expected selectedPeer 1 (unchanged), got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Down_IgnoredWhenFocusNotPeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}, {ID: "p2"}}, "ip", "10.0.0.1")
	a.focus = FocusDialog

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0 (unchanged), got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleKey_Enter_IgnoredWhenFocusNotPeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "Peer"}}, "ip", "10.0.0.1")
	a.focus = FocusDialog

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})

	if a.state != StatePeerList {
		t.Errorf("expected state unchanged (StatePeerList), got %d", a.state)
	}
	if a.filePicker != nil {
		t.Error("expected filePicker to be nil when focus is not on peer list")
	}
}

func TestApp_HandleKey_T_IgnoredWhenFocusNotPeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1", DisplayName: "Peer"}}, "ip", "10.0.0.1")
	a.focus = FocusDialog

	a, _ = a.handleKey(tea.KeyPressMsg{Code: 't'})

	if a.state != StatePeerList {
		t.Errorf("expected state unchanged, got %d", a.state)
	}
	if a.textSend != nil {
		t.Error("expected textSend to be nil when focus is not on peer list")
	}
}

func TestApp_HandleKey_P_IgnoredWhenFocusNotPeerList(t *testing.T) {
	a := NewApp()
	a.focus = FocusDialog

	a, _ = a.handleKey(tea.KeyPressMsg{Code: 'p'})

	if a.pairedDevices != nil {
		t.Error("expected pairedDevices to be nil when focus is not on peer list")
	}
}

func TestApp_HandleKey_Up_WorksWithFocusPeerList(t *testing.T) {
	a := NewApp()
	a.peerList.SetRoomPeers([]Peer{{ID: "p1"}, {ID: "p2"}}, "ip", "10.0.0.1")
	a.peerList.SelectNext() // index 1
	a.focus = FocusPeerList

	a, _ = a.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if a.peerList.SelectedIndex() != 0 {
		t.Errorf("expected selectedPeer 0, got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_Send_LogsOnDrop(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn}))

	a := NewApp()
	a.SetLogger(logger)

	// Fill the channel buffer (capacity 64).
	for i := 0; i < 64; i++ {
		a.Send(PeerLeftMsg{PeerID: "fill"})
	}

	// The next send should be dropped and logged.
	a.Send(PeerLeftMsg{PeerID: "dropped"})

	if a.DroppedMessages() != 1 {
		t.Errorf("expected 1 dropped message, got %d", a.DroppedMessages())
	}

	logOutput := buf.String()
	if !strings.Contains(logOutput, "message dropped") {
		t.Errorf("expected 'message dropped' in log output, got %q", logOutput)
	}
	if !strings.Contains(logOutput, "PeerLeftMsg") {
		t.Errorf("expected message type in log output, got %q", logOutput)
	}
}
