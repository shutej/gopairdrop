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

	// callbacks
	OnClose func()
	OnLeave func()
	OnJoin  func(code string)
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

// Update implements tea.Model.
func (pr *PublicRoom) Update(msg tea.Msg) (*PublicRoom, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		pr.width = msg.Width
		pr.height = msg.Height
		return pr, nil

	case tea.KeyPressMsg:
		return pr.handleKey(msg)
	}

	return pr, nil
}

// handleKey processes keyboard input for the PublicRoom component.
func (pr *PublicRoom) handleKey(msg tea.KeyPressMsg) (*PublicRoom, tea.Cmd) {
	// If we're in a room, only handle button navigation/activation
	if pr.inRoom {
		return pr.handleRoomKeys(msg)
	}

	// If we're typing a code, handle input keys
	return pr.handleJoinKeys(msg)
}

// handleRoomKeys handles keys when we're in a room (QR visible, JOIN disabled).
func (pr *PublicRoom) handleRoomKeys(msg tea.KeyPressMsg) (*PublicRoom, tea.Cmd) {
	switch msg.String() {
	case "tab":
		pr.focusedBtn = (pr.focusedBtn + 1) % 3
		return pr, nil
	case "shift+tab":
		pr.focusedBtn = (pr.focusedBtn + 2) % 3
		return pr, nil
	case "enter":
		switch pr.focusedBtn {
		case 0: // CLOSE
			if pr.OnClose != nil {
				pr.OnClose()
			}
		case 1: // LEAVE
			if pr.OnLeave != nil {
				pr.OnLeave()
			}
		}
		return pr, nil
	}
	return pr, nil
}

// handleJoinKeys handles keys when joining a room (typing code).
func (pr *PublicRoom) handleJoinKeys(msg tea.KeyPressMsg) (*PublicRoom, tea.Cmd) {
	// Button navigation
	switch msg.String() {
	case "tab":
		pr.focusedBtn = (pr.focusedBtn + 1) % 3
		return pr, nil
	case "shift+tab":
		pr.focusedBtn = (pr.focusedBtn + 2) % 3
		return pr, nil
	case "enter":
		// Activate focused button
		switch pr.focusedBtn {
		case 0: // CLOSE
			if pr.OnClose != nil {
				pr.OnClose()
			}
		case 1: // LEAVE
			if pr.OnLeave != nil {
				pr.OnLeave()
			}
		case 2: // JOIN
			if !pr.joinDisabled {
				code := pr.getCode()
				if pr.OnJoin != nil {
					pr.OnJoin(code)
				}
			}
		}
		return pr, nil
	}

	// Character input for the focused textinput
	key := msg.Key()
	if key.Text != "" {
		pr.inputs[pr.focusedInput].SetValue(key.Text)
		pr.advanceInput()
		return pr, nil
	}

	// Backspace
	if msg.String() == "backspace" && pr.focusedInput > 0 {
		pr.focusedInput--
		// Re-focus the previous input
		cmd := pr.inputs[pr.focusedInput].Focus()
		return pr, cmd
	}

	return pr, nil
}

// advanceInput moves focus to the next input box.
func (pr *PublicRoom) advanceInput() {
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

	_ = cmd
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
func (pr *PublicRoom) SetRoomCode(code string) {
	pr.roomCode = code
	pr.inRoom = true
	pr.joinDisabled = true
	pr.clearInputs()
	pr.generateQR()
}

// SetJoinMode prepares the component for user to type a room code.
func (pr *PublicRoom) SetJoinMode() {
	pr.inRoom = false
	pr.roomCode = ""
	pr.qrString = ""
	pr.joinDisabled = true
	pr.focusedInput = 0
	pr.clearInputs()
}

// clearInputs resets all input boxes.
func (pr *PublicRoom) clearInputs() {
	for i := range pr.inputs {
		pr.inputs[i].SetValue("")
		pr.inputs[i].Blur()
	}
	cmd := pr.inputs[0].Focus()
	_ = cmd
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

	const contentWidth = 50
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

	const contentWidth = 50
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

// renderButtons renders the CLOSE / LEAVE / JOIN button row.
func (pr *PublicRoom) renderButtons() string {
	closeBtn := Button{Label: "CLOSE", Active: pr.focusedBtn == 0}
	leaveBtn := Button{Label: "LEAVE", Active: pr.focusedBtn == 1}

	joinLabel := "JOIN"
	joinBtn := Button{
		Label:    joinLabel,
		Active:   pr.focusedBtn == 2,
		Disabled: pr.joinDisabled,
	}

	buttons := []Button{closeBtn, leaveBtn, joinBtn}
	return Buttons(buttons, pr.theme.Buttons, 50)
}
