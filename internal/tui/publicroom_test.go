package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestNewPublicRoom(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	if pr == nil {
		t.Fatal("NewPublicRoom returned nil")
	}
	if pr.inRoom {
		t.Error("new PublicRoom should not be in a room")
	}
	if pr.action != prActionClose {
		t.Errorf("new PublicRoom action should be close, got %s", pr.action)
	}
}

func TestPublicRoomSetRoomCode(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.RoomURL = func(code string) string { return "https://example.com/?room_id=" + code }
	pr.SetRoomCode("ABC12")

	if !pr.inRoom {
		t.Error("should be in room after SetRoomCode")
	}
	if pr.roomCode != "ABC12" {
		t.Errorf("roomCode should be ABC12, got %s", pr.roomCode)
	}
	if pr.qrString == "" {
		t.Error("qrString should not be empty after SetRoomCode")
	}
}

func TestPublicRoomSetJoinMode(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.SetJoinMode()

	if pr.inRoom {
		t.Error("should not be in room after SetJoinMode")
	}
	if pr.roomCode != "" {
		t.Errorf("roomCode should be empty, got %s", pr.roomCode)
	}
	if pr.qrString != "" {
		t.Error("qrString should be empty after SetJoinMode")
	}
}

func TestPublicRoomViewInRoom(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.width = 80
	pr.height = 24

	view := pr.View()
	// Room code is spaced with 3 spaces between chars.
	if !strings.Contains(view, "A") || !strings.Contains(view, "B") || !strings.Contains(view, "C") {
		t.Error("view should contain room code characters")
	}
	if !strings.Contains(view, "Input this room ID") {
		t.Error("view should contain invite text")
	}
	if !strings.Contains(view, "Close") {
		t.Error("view should contain Close option")
	}
	if !strings.Contains(view, "Leave") {
		t.Error("view should contain Leave option")
	}
	if !strings.Contains(view, "Join") {
		t.Error("view should contain Join option")
	}
	if !strings.Contains(view, "OR") {
		t.Error("view should contain OR divider")
	}
}

func TestPublicRoomViewJoinMode(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetJoinMode()
	pr.width = 80
	pr.height = 24

	view := pr.View()
	if !strings.Contains(view, "Enter room ID") {
		t.Error("view should contain join hint")
	}
	if !strings.Contains(view, "Close") {
		t.Error("view should contain Close option")
	}
}

func TestPublicRoomHandleMsgEnterClose(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")

	// Default button selection is Close, Enter should close.
	action, _ := pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestPublicRoomHandleMsgEnterLeave(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")

	// Navigate right to Leave button using tab, then Enter.
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	action, _ := pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionLeaveRoom); !ok {
		t.Errorf("expected ActionLeaveRoom, got %T", action)
	}
}

func TestPublicRoomHandleMsgTabNavigation(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")

	// Tab navigates to next button (Close -> Leave).
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.buttonIdx != 1 {
		t.Errorf("expected buttonIdx 1 after tab, got %d", pr.buttonIdx)
	}

	// Tab again (Leave -> Join).
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.buttonIdx != 2 {
		t.Errorf("expected buttonIdx 2 after second tab, got %d", pr.buttonIdx)
	}

	// Tab wraps around (Join -> Close).
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.buttonIdx != 0 {
		t.Errorf("expected buttonIdx 0 after wrap, got %d", pr.buttonIdx)
	}
}

func TestPublicRoomJoinModeTyping(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetJoinMode()
	pr.width = 80
	pr.height = 24

	for _, ch := range []rune{'A', 'B', 'C', '1', '2'} {
		pr.HandleMsg(tea.KeyPressMsg{Text: string(ch)})
	}

	if pr.getCode() != "ABC12" {
		t.Errorf("getCode should be ABC12, got %s", pr.getCode())
	}
}

func TestPublicRoomJoinModeJoin(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetJoinMode()

	for _, ch := range []rune{'A', 'B', 'C', '1', '2'} {
		pr.HandleMsg(tea.KeyPressMsg{Text: string(ch)})
	}

	// Navigate to Join option using tab (right twice from Close), then Enter.
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	action, _ := pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	joinAction, ok := action.(ActionJoinRoom)
	if !ok {
		t.Fatalf("expected ActionJoinRoom, got %T", action)
	}
	if joinAction.RoomCode != "ABC12" {
		t.Errorf("joined code should be ABC12, got %s", joinAction.RoomCode)
	}
}

func TestPublicRoomJoinModeBackspace(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetJoinMode()

	for _, ch := range []rune{'A', 'B', 'C', '1', '2'} {
		pr.HandleMsg(tea.KeyPressMsg{Text: string(ch)})
	}

	if pr.getCode() != "ABC12" {
		t.Fatalf("expected ABC12 before backspace, got %s", pr.getCode())
	}

	// Backspace removes last character.
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if pr.getCode() != "ABC1" {
		t.Errorf("after backspace, expected ABC1, got %s", pr.getCode())
	}

	// Another backspace.
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if pr.getCode() != "ABC" {
		t.Errorf("after second backspace, expected ABC, got %s", pr.getCode())
	}
}

func TestPublicRoomWindowResize(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.width = 40
	pr.height = 20

	action, _ := pr.HandleMsg(tea.WindowSizeMsg{Width: 120, Height: 40})
	if action != nil {
		t.Error("WindowResize should not return an action")
	}
	if pr.width != 120 {
		t.Errorf("width should be 120, got %d", pr.width)
	}
	if pr.height != 40 {
		t.Errorf("height should be 40, got %d", pr.height)
	}
}

func TestPublicRoomAppIntegration(t *testing.T) {
	app := NewApp()
	app.SetPublicRoomMode(ModeCreate, "")

	if !app.popoverVisible() {
		t.Error("popover should be visible after SetPublicRoomMode")
	}
	if app.roomPopover == nil {
		t.Error("roomPopover should be initialized")
	}
}

func TestPublicRoomAppHandlePublicRoomMsg(t *testing.T) {
	app := NewApp()
	app.SetPublicRoomMode(ModeCreate, "")

	model, _ := app.Update(PublicRoomMsg{
		RoomCreated: &RoomCreatedMsg{RoomCode: "XYZ99"},
	})
	app = model.(*App)

	if app.roomPopover == nil {
		t.Fatal("roomPopover should not be nil")
	}
	if app.roomPopover.roomCode != "XYZ99" {
		t.Errorf("roomCode should be XYZ99, got %s", app.roomPopover.roomCode)
	}
	if !app.roomPopover.inRoom {
		t.Error("should be in room after RoomCreated")
	}
}

func TestPublicRoomAppCloseAction(t *testing.T) {
	app := NewApp()
	app.SetPublicRoomMode(ModeCreate, "")

	if !app.popoverVisible() {
		t.Fatal("popover should be visible")
	}

	// Enter with default Close selection should close.
	model, _ := app.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	app = model.(*App)

	if app.popoverVisible() {
		t.Error("popover should be closed after ActionClose")
	}
}

func TestPublicRoomAppLeaveAction(t *testing.T) {
	app := NewApp()
	app.SetPublicRoomMode(ModeCreate, "")
	app.roomPopover.SetRoomCode("ABC12")

	leaveRoomCalled := false
	app.OnLeaveRoom = func() {
		leaveRoomCalled = true
	}

	// Navigate to Leave (tab once to move right), then enter.
	model, _ := app.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	app = model.(*App)
	model, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	app = model.(*App)

	if app.popoverVisible() {
		t.Error("popover should be closed after ActionLeaveRoom")
	}
	if !leaveRoomCalled {
		t.Error("OnLeaveRoom should have been called")
	}
}

func TestPublicRoomAutoCreateOnFirstOpen(t *testing.T) {
	app := NewApp()
	createCalled := false
	app.OnCreateRoom = func() {
		createCalled = true
	}

	// Pressing 'j' when not in a room should auto-create one.
	app.Update(tea.KeyPressMsg{Code: 'j'})

	if !app.popoverVisible() {
		t.Error("popover should be visible after pressing j")
	}
	if !createCalled {
		t.Error("OnCreateRoom should have been called automatically")
	}
}

func TestPublicRoomNoAutoCreateWhenInRoom(t *testing.T) {
	app := NewApp()
	app.statusLine.SetRoomID("abc12")
	createCalled := false
	app.OnCreateRoom = func() {
		createCalled = true
	}

	// Pressing 'j' when already in a room should NOT auto-create.
	app.Update(tea.KeyPressMsg{Code: 'j'})

	if !app.popoverVisible() {
		t.Error("popover should be visible after pressing j")
	}
	if createCalled {
		t.Error("OnCreateRoom should NOT have been called when already in a room")
	}
}

func TestPublicRoomInRoomTypingRoomCode(t *testing.T) {
	// Regression: when already in a room the input boxes are rendered below
	// the OR divider, but typing characters was being blocked by the
	// "if !pr.inRoom" guard. Users must be able to type a room code to join
	// a different room while already in one.
	pr := NewPublicRoom(DefaultTheme())
	pr.RoomURL = func(code string) string { return "https://example.com/?room_id=" + code }
	pr.SetRoomCode("ABC12")

	if !pr.inRoom {
		t.Fatal("precondition: should be inRoom")
	}

	for _, ch := range []rune{'X', 'Y', 'Z', '9', '9'} {
		pr.HandleMsg(tea.KeyPressMsg{Text: string(ch)})
	}

	if pr.getCode() != "XYZ99" {
		t.Errorf("expected code XYZ99 while inRoom, got %q", pr.getCode())
	}

	// Backspace should also work while inRoom.
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if pr.getCode() != "XYZ9" {
		t.Errorf("expected code XYZ9 after backspace while inRoom, got %q", pr.getCode())
	}
}

func TestPublicRoomHandleMsgEsc(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")

	action, _ := pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose on esc, got %T", action)
	}
}
