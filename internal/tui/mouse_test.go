package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// === ButtonHitTest ===

func TestButtonHitTest(t *testing.T) {
	tests := []struct {
		name     string
		btnCount int
		width    int
		x        int
		want     int
	}{
		{"no buttons", 0, 42, 10, -1},
		{"2 buttons, hit first at x=0", 2, 42, 0, 0},
		{"2 buttons, hit first at x=5", 2, 42, 5, 0},
		{"2 buttons, hit second at x=30", 2, 42, 30, 1},
		{"2 buttons, miss at x=100", 2, 42, 100, -1},
		{"3 buttons, hit first", 3, 46, 0, 0},
		{"3 buttons, hit third", 3, 46, 40, 2},
		{"1 button, hit it", 1, 42, 5, 0},
		{"negative x", 2, 42, -1, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ButtonHitTest(tt.btnCount, tt.width, tt.x)
			if got != tt.want {
				t.Errorf("ButtonHitTest(%d, %d, %d) = %d, want %d",
					tt.btnCount, tt.width, tt.x, got, tt.want)
			}
		})
	}
}

// === MouseClickable interface satisfaction ===

func TestMouseClickable_InterfaceSatisfaction(t *testing.T) {
	theme := DefaultTheme()

	// All button-bearing components should implement MouseClickable.
	var _ MouseClickable = NewTransferRequest(theme, "peer", nil, 0)
	var _ MouseClickable = NewPublicRoom(theme)
	var _ MouseClickable = NewTextReceive(theme, "peer", "text")
	var _ MouseClickable = NewFilePicker(theme, "p1", "peer")
}

// === TransferRequest mouse clicks ===

func TestTransferRequest_HandleMouseClick_Accept(t *testing.T) {
	theme := DefaultTheme()
	tr := NewTransferRequest(theme, "Alice", []FileInfo{{Name: "test.txt", Size: 100}}, 100)

	// Render the view to find the button row.
	view := tr.view()
	totalHeight := strings.Count(view, "\n") + 1

	// Button zone is the last buttonRowHeight lines before bottom border.
	btnY := totalHeight - 1 - buttonRowHeight

	// Click on the first button (ACCEPT) at the button row.
	action := tr.HandleMouseClick(boxContentOffset+1, btnY)
	if _, ok := action.(ActionAcceptTransfer); !ok {
		t.Errorf("expected ActionAcceptTransfer, got %T", action)
	}
}

func TestTransferRequest_HandleMouseClick_Reject(t *testing.T) {
	theme := DefaultTheme()
	tr := NewTransferRequest(theme, "Alice", []FileInfo{{Name: "test.txt", Size: 100}}, 100)

	view := tr.view()
	totalHeight := strings.Count(view, "\n") + 1
	btnY := totalHeight - 1 - buttonRowHeight

	// Click on the second button (REJECT) — at a high X offset.
	action := tr.HandleMouseClick(boxContentOffset+30, btnY)
	if _, ok := action.(ActionRejectTransfer); !ok {
		t.Errorf("expected ActionRejectTransfer, got %T", action)
	}
}

func TestTransferRequest_HandleMouseClick_Miss(t *testing.T) {
	theme := DefaultTheme()
	tr := NewTransferRequest(theme, "Alice", []FileInfo{{Name: "test.txt", Size: 100}}, 100)

	// Click on row 0 (title area, not buttons).
	action := tr.HandleMouseClick(5, 0)
	if action != nil {
		t.Error("expected nil action at title row")
	}
}

// === TextReceive mouse clicks ===

func TestTextReceive_HandleMouseClick_Close(t *testing.T) {
	theme := DefaultTheme()
	tr := NewTextReceive(theme, "Alice", "hello world")

	view := tr.view()
	totalHeight := strings.Count(view, "\n") + 1
	btnY := totalHeight - 1 - buttonRowHeight

	action := tr.HandleMouseClick(boxContentOffset+1, btnY)
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTextReceive_HandleMouseClick_Copy(t *testing.T) {
	theme := DefaultTheme()
	tr := NewTextReceive(theme, "Alice", "hello world")

	view := tr.view()
	totalHeight := strings.Count(view, "\n") + 1
	btnY := totalHeight - 1 - buttonRowHeight

	action := tr.HandleMouseClick(boxContentOffset+30, btnY)
	copyAction, ok := action.(ActionCopyText)
	if !ok {
		t.Errorf("expected ActionCopyText, got %T", action)
	}
	if copyAction.Text != "hello world" {
		t.Errorf("expected 'hello world', got %q", copyAction.Text)
	}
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

func TestApp_HandleMouse_DelegateToDialog(t *testing.T) {
	a := NewApp()
	a.ready = true
	a.width = 80
	a.height = 24

	// Set up a transfer request dialog.
	tr := NewTransferRequest(DefaultTheme(), "Alice", []FileInfo{{Name: "test.txt", Size: 100}}, 100)
	a.transferRequest = tr
	a.transferRequestPeerID = "p1"
	a.state = StateTransferRequest
	a.focus = FocusDialog

	// Find the button row in the component's rendered output.
	view := tr.view()
	totalHeight := strings.Count(view, "\n") + 1
	// The component is rendered at Y=1 (after status line).
	// Button zone starts at component-relative btnZoneStart.
	btnZoneStart := totalHeight - 1 - buttonRowHeight
	// Global Y = 1 (status line offset) + btnZoneStart.
	globalY := 1 + btnZoneStart

	msg := tea.MouseClickMsg{X: boxContentOffset + 1, Y: globalY, Button: tea.MouseLeft}
	a.handleMouse(msg)

	// Should have accepted the transfer and transitioned to progress.
	if a.state != StateTransferProgress {
		t.Errorf("expected StateTransferProgress after accept click, got %d", a.state)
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
