package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// --- Test helpers ---

// fakeDialog is a minimal Dialog implementation for testing.
type fakeDialog struct {
	id         string
	lastMsg    tea.Msg
	action     Action
	renderText string
}

func newFakeDialog(id string) *fakeDialog {
	return &fakeDialog{id: id, renderText: "dialog:" + id}
}

func (d *fakeDialog) ID() string { return d.id }

func (d *fakeDialog) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	d.lastMsg = msg
	return d.action, nil
}

func (d *fakeDialog) Render(width, height int) string {
	return d.renderText
}

// --- Overlay tests ---

func TestOverlay_Empty(t *testing.T) {
	var o Overlay

	if o.HasDialogs() {
		t.Error("empty overlay should not have dialogs")
	}
	if o.FrontDialog() != nil {
		t.Error("empty overlay should return nil FrontDialog")
	}
	if o.ContainsDialog("any") {
		t.Error("empty overlay should not contain any dialog")
	}

	action, cmd := o.HandleMsg(tea.KeyPressMsg{Code: 'a'})
	if action != nil {
		t.Errorf("expected nil action from empty overlay, got %T", action)
	}
	if cmd != nil {
		t.Errorf("expected nil cmd from empty overlay, got %T", cmd)
	}

	rendered := o.Render(80, 24)
	if rendered != "" {
		t.Errorf("expected empty render from empty overlay, got %q", rendered)
	}
}

func TestOverlay_OpenDialog(t *testing.T) {
	var o Overlay
	d := newFakeDialog("test")

	o.OpenDialog(d)

	if !o.HasDialogs() {
		t.Error("expected HasDialogs to be true after OpenDialog")
	}
	if !o.ContainsDialog("test") {
		t.Error("expected ContainsDialog to be true for 'test'")
	}
	if o.FrontDialog() != d {
		t.Error("expected FrontDialog to be the opened dialog")
	}
}

func TestOverlay_OpenDialog_DuplicateID_BringsToFront(t *testing.T) {
	var o Overlay
	d1 := newFakeDialog("a")
	d2 := newFakeDialog("b")
	d3 := newFakeDialog("a") // same ID as d1

	o.OpenDialog(d1)
	o.OpenDialog(d2)

	if o.FrontDialog() != d2 {
		t.Error("expected d2 to be front after opening a, b")
	}

	o.OpenDialog(d3) // should replace d1 and push d3 to front

	if o.FrontDialog() != d3 {
		t.Error("expected d3 to be front after opening duplicate 'a'")
	}

	// Stack should be [b, d3], not [a, b, d3]
	o.CloseFrontDialog() // removes d3
	if o.FrontDialog() != d2 {
		t.Error("expected d2 after removing d3")
	}
	o.CloseFrontDialog() // removes d2
	if o.HasDialogs() {
		t.Error("expected empty stack after removing all")
	}
}

func TestOverlay_CloseDialog(t *testing.T) {
	var o Overlay
	d1 := newFakeDialog("a")
	d2 := newFakeDialog("b")

	o.OpenDialog(d1)
	o.OpenDialog(d2)

	o.CloseDialog("a")

	if o.ContainsDialog("a") {
		t.Error("expected 'a' to be removed")
	}
	if !o.ContainsDialog("b") {
		t.Error("expected 'b' to still be present")
	}
	if o.FrontDialog() != d2 {
		t.Error("expected 'b' to be front after removing 'a'")
	}
}

func TestOverlay_CloseDialog_NotFound(t *testing.T) {
	var o Overlay
	o.OpenDialog(newFakeDialog("a"))

	o.CloseDialog("nonexistent") // should not panic

	if !o.HasDialogs() {
		t.Error("expected dialog to still be present")
	}
}

func TestOverlay_CloseFrontDialog(t *testing.T) {
	var o Overlay
	d1 := newFakeDialog("a")
	d2 := newFakeDialog("b")

	o.OpenDialog(d1)
	o.OpenDialog(d2)

	o.CloseFrontDialog()

	if o.FrontDialog() != d1 {
		t.Error("expected 'a' to be front after closing 'b'")
	}
	if o.ContainsDialog("b") {
		t.Error("expected 'b' to be gone after CloseFrontDialog")
	}
}

func TestOverlay_CloseFrontDialog_Empty(t *testing.T) {
	var o Overlay
	o.CloseFrontDialog() // should not panic
}

func TestOverlay_BringToFront(t *testing.T) {
	var o Overlay
	d1 := newFakeDialog("a")
	d2 := newFakeDialog("b")
	d3 := newFakeDialog("c")

	o.OpenDialog(d1)
	o.OpenDialog(d2)
	o.OpenDialog(d3)

	o.BringToFront("a")

	if o.FrontDialog() != d1 {
		t.Error("expected 'a' to be front after BringToFront")
	}

	// Order should be [b, c, a]
	o.CloseFrontDialog() // removes a
	if o.FrontDialog() != d3 {
		t.Error("expected 'c' after removing 'a'")
	}
}

func TestOverlay_BringToFront_NotFound(t *testing.T) {
	var o Overlay
	d := newFakeDialog("a")
	o.OpenDialog(d)

	o.BringToFront("nonexistent") // should not panic

	if o.FrontDialog() != d {
		t.Error("expected 'a' to still be front")
	}
}

func TestOverlay_BringToFront_AlreadyFront(t *testing.T) {
	var o Overlay
	d := newFakeDialog("a")
	o.OpenDialog(d)

	o.BringToFront("a") // already front, should be no-op

	if o.FrontDialog() != d {
		t.Error("expected 'a' to still be front")
	}
}

func TestOverlay_HandleMsg_RoutesToFrontOnly(t *testing.T) {
	var o Overlay
	back := newFakeDialog("back")
	back.action = ActionClose{}
	front := newFakeDialog("front")
	front.action = ActionSendText{Text: "hello"}

	o.OpenDialog(back)
	o.OpenDialog(front)

	msg := tea.KeyPressMsg{Code: 'x'}
	action, _ := o.HandleMsg(msg)

	// Front should have received the message.
	if front.lastMsg == nil {
		t.Error("expected front dialog to receive the message")
	}
	// Back should NOT have received the message.
	if back.lastMsg != nil {
		t.Error("expected back dialog to NOT receive the message")
	}

	// Action should be from front dialog.
	if _, ok := action.(ActionSendText); !ok {
		t.Errorf("expected ActionSendText from front, got %T", action)
	}
}

func TestOverlay_HandleMsg_ReturnsNilAction(t *testing.T) {
	var o Overlay
	d := newFakeDialog("a")
	d.action = nil // explicit nil action
	o.OpenDialog(d)

	action, _ := o.HandleMsg(tea.KeyPressMsg{Code: 'x'})
	if action != nil {
		t.Errorf("expected nil action, got %T", action)
	}
}

func TestOverlay_Render_ReturnsEmpty_WhenNoDialogs(t *testing.T) {
	var o Overlay
	result := o.Render(80, 24)
	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

func TestOverlay_Render_RendersFrontDialog(t *testing.T) {
	var o Overlay
	back := newFakeDialog("back")
	back.renderText = "BACK CONTENT"
	front := newFakeDialog("front")
	front.renderText = "FRONT CONTENT"

	o.OpenDialog(back)
	o.OpenDialog(front)

	result := o.Render(80, 24)
	if !strings.Contains(result, "FRONT CONTENT") {
		t.Error("expected render output to contain FRONT CONTENT")
	}
	if strings.Contains(result, "BACK CONTENT") {
		t.Error("expected render output to NOT contain BACK CONTENT")
	}
}

func TestOverlay_Stacking_TransferDuringPublicRoom(t *testing.T) {
	var o Overlay
	room := newFakeDialog("public-room")
	transfer := newFakeDialog("transfer-request")

	o.OpenDialog(room)
	o.OpenDialog(transfer)

	// Transfer should be front.
	if o.FrontDialog() != transfer {
		t.Error("expected transfer to be front")
	}

	// Close transfer, room should be back on top.
	o.CloseFrontDialog()
	if o.FrontDialog() != room {
		t.Error("expected room to be front after closing transfer")
	}
}

// --- DrawCenter tests ---

func TestDrawCenter_CentersHorizontally(t *testing.T) {
	content := "hello"
	result := DrawCenter(content, 20, 1)

	// "hello" is 5 chars wide, (20-5)/2 = 7 spaces of left padding
	if !strings.Contains(result, "       hello") {
		t.Errorf("expected centered content, got %q", result)
	}
}

func TestDrawCenter_CentersVertically(t *testing.T) {
	content := "hello"
	result := DrawCenter(content, 20, 5)

	// 1 line of content in 5-line space → (5-1)/2 = 2 lines of top padding
	lines := strings.Split(result, "\n")
	// First 2 lines should be empty (top padding).
	if len(lines) < 3 {
		t.Fatalf("expected at least 3 lines, got %d", len(lines))
	}
	if strings.TrimSpace(lines[0]) != "" {
		t.Error("expected first line to be empty (top padding)")
	}
	if strings.TrimSpace(lines[1]) != "" {
		t.Error("expected second line to be empty (top padding)")
	}
	if !strings.Contains(lines[2], "hello") {
		t.Errorf("expected content on third line, got %q", lines[2])
	}
}

func TestDrawCenter_NopadWhenContentLarger(t *testing.T) {
	content := "this is a very long line that exceeds the width"
	result := DrawCenter(content, 10, 1)

	// Should not have left padding when content is wider than viewport.
	if strings.HasPrefix(result, " ") {
		t.Error("expected no left padding when content exceeds width")
	}
}

func TestDrawCenter_MultilineContent(t *testing.T) {
	content := "line1\nline2\nline3"
	result := DrawCenter(content, 20, 3)

	// 3 lines in 3-line space → no vertical padding.
	lines := strings.Split(result, "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %v", len(lines), lines)
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			t.Error("expected no empty lines when content fills height")
		}
	}
}

// --- Action type tests ---

func TestActionTypes_AreDistinct(t *testing.T) {
	// Verify that key action types are distinguishable via type switch.
	actions := []Action{
		ActionClose{},
		ActionAcceptTransfer{},
		ActionRejectTransfer{},
		ActionFileSelected{Paths: []string{"/tmp/f"}},
		ActionSendText{Text: "hi"},
		ActionCopyText{Text: "copied"},
		ActionOpenDir{Path: "/tmp"},
		ActionJoinPairing{Key: "123456"},
		ActionInitiatePairing{},
		ActionUnpair{RoomSecret: "secret"},
		ActionToggleAutoAccept{RoomSecret: "s", Enabled: true},
	}

	types := make(map[string]bool)
	for _, a := range actions {
		typeName := typeString(a)
		if types[typeName] {
			t.Errorf("duplicate action type: %s", typeName)
		}
		types[typeName] = true
	}

	if len(types) != len(actions) {
		t.Errorf("expected %d distinct types, got %d", len(actions), len(types))
	}
}

func typeString(a Action) string {
	switch a.(type) {
	case ActionClose:
		return "ActionClose"
	case ActionAcceptTransfer:
		return "ActionAcceptTransfer"
	case ActionRejectTransfer:
		return "ActionRejectTransfer"
	case ActionFileSelected:
		return "ActionFileSelected"
	case ActionSendText:
		return "ActionSendText"
	case ActionCopyText:
		return "ActionCopyText"
	case ActionOpenDir:
		return "ActionOpenDir"
	case ActionJoinPairing:
		return "ActionJoinPairing"
	case ActionInitiatePairing:
		return "ActionInitiatePairing"
	case ActionUnpair:
		return "ActionUnpair"
	case ActionToggleAutoAccept:
		return "ActionToggleAutoAccept"
	default:
		return "unknown"
	}
}
