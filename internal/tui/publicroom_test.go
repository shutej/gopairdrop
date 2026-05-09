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
	if pr.joinDisabled {
		t.Error("new PublicRoom should have join enabled")
	}
}

func TestPublicRoomSetRoomCode(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.RoomURL = func(code string) string { return "https://example.com/?publicRoomId=" + code }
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
	if !pr.joinDisabled {
		t.Error("join should be disabled when in room")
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
	if !strings.Contains(view, "A B C 1 2") {
		t.Error("view should contain room code")
	}
	if !strings.Contains(view, "Input this room ID") {
		t.Error("view should contain invite text")
	}
	if !strings.Contains(view, "CLOSE") {
		t.Error("view should contain CLOSE button")
	}
	if !strings.Contains(view, "LEAVE") {
		t.Error("view should contain LEAVE button")
	}
	if !strings.Contains(view, "JOIN") {
		t.Error("view should contain JOIN button")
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
	if strings.Contains(view, "A B C") {
		t.Error("join mode view should not contain room code")
	}
	if !strings.Contains(view, "Enter room ID") {
		t.Error("view should contain join hint")
	}
	if !strings.Contains(view, "CLOSE") {
		t.Error("view should contain CLOSE button")
	}
}

func TestPublicRoomHandleMsgTab(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.width = 80
	pr.height = 24

	if pr.focusedBtn != 0 {
		t.Errorf("initial focusedBtn should be 0, got %d", pr.focusedBtn)
	}

	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.focusedBtn != 1 {
		t.Errorf("after tab, focusedBtn should be 1, got %d", pr.focusedBtn)
	}

	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.focusedBtn != 2 {
		t.Errorf("after tab, focusedBtn should be 2, got %d", pr.focusedBtn)
	}

	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.focusedBtn != 0 {
		t.Errorf("after tab wrap, focusedBtn should be 0, got %d", pr.focusedBtn)
	}
}

func TestPublicRoomHandleMsgShiftTab(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.width = 80
	pr.height = 24

	pr.focusedBtn = 2

	pr.HandleMsg(tea.KeyPressMsg{Text: "shift+tab"})
	if pr.focusedBtn != 1 {
		t.Errorf("after shift+tab, focusedBtn should be 1, got %d", pr.focusedBtn)
	}

	pr.HandleMsg(tea.KeyPressMsg{Text: "shift+tab"})
	if pr.focusedBtn != 0 {
		t.Errorf("after shift+tab, focusedBtn should be 0, got %d", pr.focusedBtn)
	}

	pr.HandleMsg(tea.KeyPressMsg{Text: "shift+tab"})
	if pr.focusedBtn != 2 {
		t.Errorf("after shift+tab wrap, focusedBtn should be 2, got %d", pr.focusedBtn)
	}
}

func TestPublicRoomHandleMsgEnterClose(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.focusedBtn = 0 // CLOSE

	action, _ := pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestPublicRoomHandleMsgEnterLeave(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.focusedBtn = 1 // LEAVE

	action, _ := pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionLeaveRoom); !ok {
		t.Errorf("expected ActionLeaveRoom, got %T", action)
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

	if pr.joinDisabled {
		t.Error("join should be enabled when all 5 chars entered")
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

	pr.focusedBtn = 2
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

	// First backspace clears current input value but stays on same input.
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if pr.focusedInput != 4 {
		t.Errorf("after first backspace, focusedInput should be 4, got %d", pr.focusedInput)
	}
	if pr.inputs[4].Value() != "" {
		t.Errorf("after first backspace, input 4 should be empty, got %q", pr.inputs[4].Value())
	}

	// Second backspace on empty input moves focus back and clears previous.
	pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if pr.focusedInput != 3 {
		t.Errorf("after second backspace, focusedInput should be 3, got %d", pr.focusedInput)
	}
	if pr.inputs[3].Value() != "" {
		t.Errorf("after second backspace, input 3 should be empty, got %q", pr.inputs[3].Value())
	}
}

func TestPublicRoomButtons(t *testing.T) {
	style := NewButtonStyle()

	btns := []Button{
		{Label: "CLOSE", Active: true},
		{Label: "LEAVE", Active: false},
		{Label: "JOIN", Active: false, Disabled: true},
	}

	output := Buttons(btns, style, 50)
	if output == "" {
		t.Error("Buttons should render output")
	}
	if !strings.Contains(output, "CLOSE") {
		t.Error("output should contain CLOSE")
	}
	if !strings.Contains(output, "LEAVE") {
		t.Error("output should contain LEAVE")
	}
	if !strings.Contains(output, "JOIN") {
		t.Error("output should contain JOIN")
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

	// Press enter with CLOSE button focused (default focusedBtn=0)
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

	// Tab to LEAVE button, then enter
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

func TestPublicRoomHandleMsgEsc(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")

	action, _ := pr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose on esc, got %T", action)
	}
}
