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
