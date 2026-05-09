package tui

import (
	"bytes"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	qrterminal "github.com/mdp/qrterminal/v3"
)

// PublicRoomMsg is a message type for public room events.
type PublicRoomMsg struct {
	// RoomCreated is set when the server creates a room.
	RoomCreated *RoomCreatedMsg
	// RoomJoined is set when the client joins a room.
	RoomJoined *RoomJoinedMsg
	// RoomLeft is set when the client leaves a room.
	RoomLeft *RoomLeftMsg
	// RoomIDInvalid is set when the room code is invalid.
	RoomIDInvalid *RoomIDInvalidMsg
}

// RoomCreatedMsg indicates a new public room was created.
type RoomCreatedMsg struct {
	RoomCode string
}

// RoomJoinedMsg indicates the client joined a room.
type RoomJoinedMsg struct {
	RoomCode string
}

// RoomLeftMsg indicates the client left a room.
type RoomLeftMsg struct{}

// RoomIDInvalidMsg indicates an invalid room code.
type RoomIDInvalidMsg struct {
	RoomCode string
}

// PublicRoom is a self-contained Bubbletea V2 component that renders the
// PairDrop public room dialog, mirroring the web UI layout:
//   - QR code with room URL at the top
//   - Room code displayed as spaced characters
//   - "OR" divider
//   - 5-character input boxes
//   - CLOSE / LEAVE / JOIN buttons
type PublicRoom struct {
	theme    Theme
	roomCode string
	qrString string

	inputs [5]textinput.Model

	focusedInput int
	focusedBtn   int // 0=close, 1=leave, 2=join

	width  int
	height int

	// inRoom tracks whether we're currently in a public room.
	// When true, QR is shown and JOIN is disabled.
	// When false, QR is hidden and JOIN is enabled (waiting for user to type).
	inRoom bool

	// joinDisabled when JOIN button should be disabled.
	joinDisabled bool

	// RoomURL is a function that returns the full public room URL for a given
	// room code, suitable for embedding in a QR code. This is injected to
	// avoid hardcoding pairdrop.net in the TUI layer.
	RoomURL func(roomCode string) string
}

// NewPublicRoom creates a new PublicRoom component.
func NewPublicRoom(theme Theme) *PublicRoom {
	pr := &PublicRoom{
		theme:  theme,
		inRoom: false,
	}

	pr.initInputs()
	return pr
}

// initInputs sets up the 5 character input boxes.
func (pr *PublicRoom) initInputs() {
	for i := range pr.inputs {
		m := textinput.New()
		m.CharLimit = 1
		m.SetWidth(4)
		m.Placeholder = ""
		m.Prompt = ""

		styles := textinput.DefaultDarkStyles()
		styles.Cursor.Color = pr.theme.Text
		styles.Cursor.Shape = tea.CursorBlock
		styles.Cursor.Blink = true
		styles.Focused.Text = styles.Focused.Text.Foreground(pr.theme.Text)
		styles.Blurred.Placeholder = styles.Blurred.Placeholder.Foreground(pr.theme.Border)
		m.SetStyles(styles)

		pr.inputs[i] = m
	}
}

// Init implements tea.Model.
func (pr *PublicRoom) Init() tea.Cmd {
	return nil
}

// advanceInput moves focus to the next input box and returns the Focus command.
func (pr *PublicRoom) advanceInput() tea.Cmd {
	// Blur current
	pr.inputs[pr.focusedInput].Blur()

	// Move to next
	pr.focusedInput++
	if pr.focusedInput >= 5 {
		pr.focusedInput = 4
	}

	// Focus new
	cmd := pr.inputs[pr.focusedInput].Focus()

	// Check if all filled
	allFilled := true
	for i := 0; i < 5; i++ {
		if pr.inputs[i].Value() == "" {
			allFilled = false
			break
		}
	}
	pr.joinDisabled = !allFilled

	return cmd
}

// getCode returns the 5-character room code.
func (pr *PublicRoom) getCode() string {
	var sb strings.Builder
	for i := 0; i < 5; i++ {
		sb.WriteString(pr.inputs[i].Value())
	}
	return sb.String()
}

// SetRoomCode is called when the server creates or joins a room.
func (pr *PublicRoom) SetRoomCode(code string) tea.Cmd {
	pr.roomCode = code
	pr.inRoom = true
	pr.joinDisabled = true
	cmd := pr.clearInputs()
	pr.generateQR()
	return cmd
}

// SetJoinMode prepares the component for user to type a room code.
func (pr *PublicRoom) SetJoinMode() tea.Cmd {
	pr.inRoom = false
	pr.roomCode = ""
	pr.qrString = ""
	pr.joinDisabled = true
	pr.focusedInput = 0
	return pr.clearInputs()
}

// clearInputs resets all input boxes and returns the Focus command.
func (pr *PublicRoom) clearInputs() tea.Cmd {
	for i := range pr.inputs {
		pr.inputs[i].SetValue("")
		pr.inputs[i].Blur()
	}
	return pr.inputs[0].Focus()
}

// generateQR generates the QR code string for the current room code.
func (pr *PublicRoom) generateQR() {
	if pr.roomCode == "" {
		pr.qrString = ""
		return
	}

	var roomURL string
	if pr.RoomURL != nil {
		roomURL = pr.RoomURL(pr.roomCode)
	}
	if roomURL == "" {
		pr.qrString = ""
		return
	}

	var buf bytes.Buffer
	qrterminal.GenerateWithConfig(roomURL, qrterminal.Config{
		Writer:    &buf,
		BlackChar: pr.theme.QRBlackChar,
		WhiteChar: pr.theme.QRWhiteChar,
		QuietZone: 1,
	})
	pr.qrString = buf.String()
}

// View implements tea.Model.
func (pr *PublicRoom) View() string {
	var sb strings.Builder

	if pr.inRoom {
		sb.WriteString(pr.viewInRoom())
	} else {
		sb.WriteString(pr.viewJoinMode())
	}

	return sb.String()
}

// viewInRoom renders when we're in a room (QR + code visible).
func (pr *PublicRoom) viewInRoom() string {
	var sb strings.Builder

	contentWidth := DialogContentWidthWide
	margin := 0
	if pr.width > contentWidth+4 {
		margin = (pr.width - contentWidth) / 2
	}
	padding := strings.Repeat(" ", margin)

	// QR code section
	if pr.qrString != "" {
		sb.WriteString(padding)
		sb.WriteString(pr.qrString)
		sb.WriteString("\n\n")
	}

	// Room code as spaced characters
	codeLine := strings.Join(strings.Split(pr.roomCode, ""), " ")
	sb.WriteString(padding)
	sb.WriteString(lipgloss.NewStyle().
		Width(contentWidth).
		Align(lipgloss.Center).
		MaxWidth(contentWidth).
		Render(codeLine))
	sb.WriteString("\n\n")

	// Instruction text
	inviteText := "Input this room ID on another device\nor scan the QR-code."
	sb.WriteString(padding)
	sb.WriteString(lipgloss.NewStyle().
		Width(contentWidth).
		Align(lipgloss.Center).
		MaxWidth(contentWidth).
		Inline(true).
		Render(inviteText))
	sb.WriteString("\n\n")

	// "OR" divider
	sb.WriteString(padding)
	sb.WriteString(pr.renderDivider(contentWidth))
	sb.WriteString("\n\n")

	// Join mode section (always visible below OR)
	sb.WriteString(padding)
	sb.WriteString(pr.renderInputBoxes())
	sb.WriteString("\n\n")

	joinHint := "Enter room ID from another device to\njoin room."
	sb.WriteString(padding)
	sb.WriteString(lipgloss.NewStyle().
		Width(contentWidth).
		Align(lipgloss.Center).
		MaxWidth(contentWidth).
		Inline(true).
		Render(joinHint))
	sb.WriteString("\n\n")

	// Buttons
	sb.WriteString(padding)
	sb.WriteString(pr.renderButtons())

	return sb.String()
}

// viewJoinMode renders when user is typing a room code (no QR).
func (pr *PublicRoom) viewJoinMode() string {
	var sb strings.Builder

	contentWidth := DialogContentWidthWide
	margin := 0
	if pr.width > contentWidth+4 {
		margin = (pr.width - contentWidth) / 2
	}
	padding := strings.Repeat(" ", margin)

	// No QR in join mode - start with divider
	sb.WriteString(padding)
	sb.WriteString(pr.renderDivider(contentWidth))
	sb.WriteString("\n\n")

	// Input boxes
	sb.WriteString(padding)
	sb.WriteString(pr.renderInputBoxes())
	sb.WriteString("\n\n")

	hint := "Enter room ID from another device to\njoin room."
	sb.WriteString(padding)
	sb.WriteString(lipgloss.NewStyle().
		Width(contentWidth).
		Align(lipgloss.Center).
		MaxWidth(contentWidth).
		Inline(true).
		Render(hint))
	sb.WriteString("\n\n")

	// Buttons
	sb.WriteString(padding)
	sb.WriteString(pr.renderButtons())

	return sb.String()
}

// renderDivider renders the "OR" divider using the theme's dim color.
func (pr *PublicRoom) renderDivider(width int) string {
	divStyle := lipgloss.NewStyle().Foreground(pr.theme.Dim)
	style := lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Center).
		MaxWidth(width)

	return style.Render(divStyle.Render(fmt.Sprintf("───────────────┐\n               └── OR ──┐\n                        │")))
}

// renderInputBoxes renders the 5 character input boxes.
func (pr *PublicRoom) renderInputBoxes() string {
	var sb strings.Builder
	for i := 0; i < 5; i++ {
		if i > 0 {
			sb.WriteString(" ")
		}
		// Render each input as a bordered box
		val := pr.inputs[i].Value()
		if val == "" {
			val = " "
		}
		box := lipgloss.NewStyle().
			Width(4).
			Align(lipgloss.Center).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(pr.theme.Border).
			Render(val)
		sb.WriteString(box)
	}
	return sb.String()
}

// HandleMouseClick handles a mouse click at component-relative coordinates.
// Returns an Action if the click was consumed, nil otherwise.
func (pr *PublicRoom) HandleMouseClick(x, y int) Action {
	hit := DialogButtonHitTest(pr.View(), 3, DialogContentWidthWide, x, y, 0, 0)
	switch hit {
	case 0: // CLOSE
		return ActionClose{}
	case 1: // LEAVE or CREATE
		if pr.inRoom {
			return ActionLeaveRoom{}
		}
		return ActionCreateRoom{}
	case 2: // JOIN
		if !pr.joinDisabled {
			return ActionJoinRoom{RoomCode: pr.getCode()}
		}
		return nil
	}
	return nil
}

// PublicRoomDialogID is the unique identifier for PublicRoom dialogs in the
// Overlay stack.
const PublicRoomDialogID = "public-room"

// ID implements Dialog.
func (pr *PublicRoom) ID() string {
	return PublicRoomDialogID
}

// HandleMsg implements Dialog. It processes a tea.Msg and returns an Action
// plus an optional tea.Cmd (e.g. cursor blink from Focus).
// Esc returns ActionClose. Button activations return ActionClose,
// ActionLeaveRoom, or ActionJoinRoom.
func (pr *PublicRoom) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		pr.width = msg.Width
		pr.height = msg.Height
		return nil, nil
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return ActionClose{}, nil
		}
		return pr.handleKeyMsg(msg)
	}
	return nil, nil
}

// handleKeyMsg processes keyboard input and returns Actions.
func (pr *PublicRoom) handleKeyMsg(msg tea.KeyPressMsg) (Action, tea.Cmd) {
	if pr.inRoom {
		return pr.handleRoomKeys(msg), nil
	}
	return pr.handleJoinKeys(msg)
}

func (pr *PublicRoom) handleRoomKeys(msg tea.KeyPressMsg) Action {
	switch msg.String() {
	case "tab":
		pr.focusedBtn = (pr.focusedBtn + 1) % 3
	case "shift+tab":
		pr.focusedBtn = (pr.focusedBtn + 2) % 3
	case "enter":
		switch pr.focusedBtn {
		case 0:
			return ActionClose{}
		case 1:
			return ActionLeaveRoom{}
		case 2:
			if !pr.joinDisabled {
				return ActionJoinRoom{RoomCode: pr.getCode()}
			}
		}
	}
	return nil
}

func (pr *PublicRoom) handleJoinKeys(msg tea.KeyPressMsg) (Action, tea.Cmd) {
	switch msg.String() {
	case "tab":
		pr.focusedBtn = (pr.focusedBtn + 1) % 3
	case "shift+tab":
		pr.focusedBtn = (pr.focusedBtn + 2) % 3
	case "enter":
		switch pr.focusedBtn {
		case 0:
			return ActionClose{}, nil
		case 1:
			return ActionCreateRoom{}, nil
		case 2:
			if !pr.joinDisabled {
				return ActionJoinRoom{RoomCode: pr.getCode()}, nil
			}
		}
		return nil, nil
	}

	// Character input for the focused textinput.
	key := msg.Key()
	if key.Text != "" {
		pr.inputs[pr.focusedInput].SetValue(key.Text)
		cmd := pr.advanceInput()
		return nil, cmd
	}

	// Backspace: clear current input value, then move focus back.
	if msg.String() == "backspace" {
		if pr.inputs[pr.focusedInput].Value() != "" {
			pr.inputs[pr.focusedInput].SetValue("")
			pr.joinDisabled = true
		} else if pr.focusedInput > 0 {
			pr.inputs[pr.focusedInput].Blur()
			pr.focusedInput--
			pr.inputs[pr.focusedInput].SetValue("")
			cmd := pr.inputs[pr.focusedInput].Focus()
			pr.joinDisabled = true
			return nil, cmd
		}
		return nil, nil
	}

	return nil, nil
}

// Render implements Dialog. It renders the public room content for the given
// viewport dimensions.
func (pr *PublicRoom) Render(width, height int) string {
	pr.width = width
	pr.height = height
	return pr.theme.boxStyle(DialogContentWidthWide).Render(pr.View())
}

// renderButtons renders the button row.
// When in a room: CLOSE / LEAVE / JOIN
// When not in a room: CLOSE / CREATE / JOIN
func (pr *PublicRoom) renderButtons() string {
	closeBtn := Button{Label: "CLOSE", Active: pr.focusedBtn == 0}

	var middleBtn Button
	if pr.inRoom {
		middleBtn = Button{Label: "LEAVE", Active: pr.focusedBtn == 1}
	} else {
		middleBtn = Button{Label: "CREATE", Active: pr.focusedBtn == 1}
	}

	joinBtn := Button{
		Label:    "JOIN",
		Active:   pr.focusedBtn == 2,
		Disabled: pr.joinDisabled,
	}

	buttons := []Button{closeBtn, middleBtn, joinBtn}
	return Buttons(buttons, pr.theme.Buttons, DialogContentWidthWide)
}
