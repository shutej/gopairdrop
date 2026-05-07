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

func TestPublicRoomInit(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	cmd := pr.Init()
	if cmd != nil {
		t.Error("Init should return nil command")
	}
}

func TestPublicRoomSetRoomCode(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.RoomURL = func(code string) string { return "https://example.com/project/?publicRoomId=" + code }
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

func TestPublicRoomHandleKeyTab(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.width = 80
	pr.height = 24

	if pr.focusedBtn != 0 {
		t.Errorf("initial focusedBtn should be 0, got %d", pr.focusedBtn)
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.focusedBtn != 1 {
		t.Errorf("after tab, focusedBtn should be 1, got %d", pr.focusedBtn)
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.focusedBtn != 2 {
		t.Errorf("after tab, focusedBtn should be 2, got %d", pr.focusedBtn)
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if pr.focusedBtn != 0 {
		t.Errorf("after tab wrap, focusedBtn should be 0, got %d", pr.focusedBtn)
	}
}

func TestPublicRoomHandleKeyShiftTab(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.width = 80
	pr.height = 24

	pr.focusedBtn = 2

	pr, _ = pr.handleKey(tea.KeyPressMsg{Text: "shift+tab"})
	if pr.focusedBtn != 1 {
		t.Errorf("after shift+tab, focusedBtn should be 1, got %d", pr.focusedBtn)
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Text: "shift+tab"})
	if pr.focusedBtn != 0 {
		t.Errorf("after shift+tab, focusedBtn should be 0, got %d", pr.focusedBtn)
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Text: "shift+tab"})
	if pr.focusedBtn != 2 {
		t.Errorf("after shift+tab wrap, focusedBtn should be 2, got %d", pr.focusedBtn)
	}
}

func TestPublicRoomHandleEnterClose(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.focusedBtn = 0 // CLOSE

	closed := false
	pr.OnClose = func() {
		closed = true
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !closed {
		t.Error("OnClose should have been called")
	}
}

func TestPublicRoomHandleEnterLeave(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetRoomCode("ABC12")
	pr.focusedBtn = 1 // LEAVE

	leaved := false
	pr.OnLeave = func() {
		leaved = true
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !leaved {
		t.Error("OnLeave should have been called")
	}
}

func TestPublicRoomJoinModeTyping(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetJoinMode()
	pr.width = 80
	pr.height = 24

	for _, ch := range []rune{'A', 'B', 'C', '1', '2'} {
		pr, _ = pr.handleKey(tea.KeyPressMsg{Text: string(ch)})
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
		pr, _ = pr.handleKey(tea.KeyPressMsg{Text: string(ch)})
	}

	joined := false
	joinedCode := ""
	pr.OnJoin = func(code string) {
		joined = true
		joinedCode = code
	}

	pr.focusedBtn = 2
	pr, _ = pr.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !joined {
		t.Error("OnJoin should have been called")
	}
	if joinedCode != "ABC12" {
		t.Errorf("joined code should be ABC12, got %s", joinedCode)
	}
}

func TestPublicRoomJoinModeBackspace(t *testing.T) {
	pr := NewPublicRoom(DefaultTheme())
	pr.SetJoinMode()

	for _, ch := range []rune{'A', 'B', 'C', '1', '2'} {
		pr, _ = pr.handleKey(tea.KeyPressMsg{Text: string(ch)})
	}

	pr, _ = pr.handleKey(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if pr.focusedInput != 3 {
		t.Errorf("after backspace, focusedInput should be 3, got %d", pr.focusedInput)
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

	pr, cmd := pr.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if cmd != nil {
		t.Error("WindowResize should not return a command")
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

	if app.state != StatePublicRoom {
		t.Errorf("state should be StatePublicRoom, got %v", app.state)
	}
	if app.publicRoom == nil {
		t.Error("publicRoom should be initialized")
	}
}

func TestPublicRoomAppHandlePublicRoomMsg(t *testing.T) {
	app := NewApp()
	app.SetPublicRoomMode(ModeCreate, "")

	model, _ := app.Update(PublicRoomMsg{
		RoomCreated: &RoomCreatedMsg{RoomCode: "XYZ99"},
	})
	app = model.(*App)

	if app.publicRoom == nil {
		t.Fatal("publicRoom should not be nil")
	}
	if app.publicRoom.roomCode != "XYZ99" {
		t.Errorf("roomCode should be XYZ99, got %s", app.publicRoom.roomCode)
	}
	if !app.publicRoom.inRoom {
		t.Error("should be in room after RoomCreated")
	}
}

func TestPublicRoomAppCloseCallback(t *testing.T) {
	app := NewApp()
	app.SetPublicRoomMode(ModeCreate, "")

	app.publicRoom.OnClose()

	if app.state != StatePeerList {
		t.Errorf("state should be StatePeerList, got %v", app.state)
	}
	if app.publicRoom != nil {
		t.Error("publicRoom should be nil after close")
	}
}

func TestPublicRoomAppLeaveCallback(t *testing.T) {
	app := NewApp()
	app.SetPublicRoomMode(ModeCreate, "")
	app.publicRoom.SetRoomCode("ABC12")

	app.publicRoom.OnLeave()

	if app.state != StatePeerList {
		t.Errorf("state should be StatePeerList, got %v", app.state)
	}
	if app.publicRoom != nil {
		t.Error("publicRoom should be nil after leave")
	}
}
