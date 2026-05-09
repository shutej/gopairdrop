package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// === MouseClickable interface satisfaction ===

func TestMouseClickable_InterfaceSatisfaction(t *testing.T) {
	theme := DefaultTheme()

	// Components that still implement MouseClickable.
	var _ MouseClickable = NewFilePicker(theme, "p1", "peer")
}

// === App.handleMouse routing ===

func TestApp_HandleMouse_PeerListClick(t *testing.T) {
	a := NewApp()
	a.ready = true
	a.width = 80
	a.height = 24
	a.peerList.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"},
		{ID: "p2", DisplayName: "Bob", DeviceName: "PC"},
	})

	// Peer list rows start at row 4 (status line + box border + title + blank).
	// Click on second peer at row 5.
	msg := tea.MouseClickMsg{X: 5, Y: 5, Button: tea.MouseLeft}
	a.handleMouse(msg)

	if a.peerList.SelectedIndex() != 1 {
		t.Errorf("expected selectedPeer=1, got %d", a.peerList.SelectedIndex())
	}
}

func TestApp_HandleMouse_JoinButton(t *testing.T) {
	a := NewApp()
	a.ready = true
	a.width = 80
	a.height = 24
	a.statusLine.connection = StatusConnected

	statusLine := a.viewStatusLine()
	joinIdx := strings.Index(statusLine, "[JOIN...]")
	if joinIdx < 0 {
		t.Fatal("expected [JOIN...] in status line")
	}

	msg := tea.MouseClickMsg{X: joinIdx, Y: 0, Button: tea.MouseLeft}
	a.handleMouse(msg)

	if !a.popoverVisible() {
		t.Error("expected popoverVisible to be true after clicking [JOIN...]")
	}
}

func TestApp_HandleMouse_OverlayBlocksMouseEvents(t *testing.T) {
	a := NewApp()
	a.ready = true
	a.width = 80
	a.height = 24
	a.showRoomPopover()

	// Mouse events should be blocked when overlay is open.
	peerClickHandled := false
	a.peerList.SetPeers([]Peer{{ID: "p1", DisplayName: "Alice"}})
	originalIdx := a.peerList.SelectedIndex()

	msg := tea.MouseClickMsg{X: 5, Y: 5, Button: tea.MouseLeft}
	a.handleMouse(msg)

	// Peer selection should not have changed because overlay blocks mouse.
	if a.peerList.SelectedIndex() != originalIdx {
		peerClickHandled = true
	}
	if peerClickHandled {
		t.Error("expected mouse event to be blocked by overlay")
	}
}

// === MouseClickable interface test ===

func TestMouseClickable_Interface(t *testing.T) {
	var mc MouseClickable = &mockMouseClickable{}
	if mc.HandleMouseClick(0, 0) != nil {
		t.Error("mock should return nil")
	}
}

type mockMouseClickable struct{}

func (m *mockMouseClickable) HandleMouseClick(x, y int) Action {
	return nil
}
