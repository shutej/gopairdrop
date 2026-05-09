package tui

import (
	"bytes"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	qrterminal "github.com/mdp/qrterminal/v3"
)

const (
	prActionClose  = "close"
	prActionCreate = "create"
	prActionLeave  = "leave"
	prActionJoin   = "join"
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
//   - "OR" divider (horizontal line with centered text)
//   - 5-character input boxes in a single horizontal row
//   - Horizontal action buttons (Close / Create|Leave / Join)
type PublicRoom struct {
	theme    Theme
	roomCode string
	qrString string

	codeInput textinput.Model
	action    string
	// buttonIdx tracks which button is focused (0=Close, 1=Create/Leave, 2=Join).
	buttonIdx int

	width  int
	height int

	// inRoom tracks whether we're currently in a public room.
	// When true, QR is shown and JOIN is disabled.
	// When false, QR is hidden and JOIN is enabled (waiting for user to type).
	inRoom bool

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
		action: prActionClose,
	}

	pr.initInput()
	pr.resetButtons()
	return pr
}

// initInput sets up the single room code text input.
func (pr *PublicRoom) initInput() {
	m := textinput.New()
	m.CharLimit = 5
	m.SetWidth(10)
	m.Placeholder = ""
	m.Prompt = ""

	styles := textinput.DefaultDarkStyles()
	styles.Cursor.Color = pr.theme.Text
	styles.Cursor.Shape = tea.CursorBlock
	styles.Cursor.Blink = true
	styles.Focused.Text = styles.Focused.Text.Foreground(pr.theme.Text)
	styles.Blurred.Placeholder = styles.Blurred.Placeholder.Foreground(pr.theme.Border)
	m.SetStyles(styles)

	pr.codeInput = m
}

// buttons returns the ordered button labels for the current mode.
func (pr *PublicRoom) buttons() []string {
	if pr.inRoom {
		return []string{"Close", "Leave", "Join"}
	}
	return []string{"Close", "Create", "Join"}
}

// buttonActions returns the action strings matching buttons().
func (pr *PublicRoom) buttonActions() []string {
	if pr.inRoom {
		return []string{prActionClose, prActionLeave, prActionJoin}
	}
	return []string{prActionClose, prActionCreate, prActionJoin}
}

// resetButtons resets button focus to the first button.
func (pr *PublicRoom) resetButtons() {
	pr.buttonIdx = 0
	pr.action = prActionClose
}

// Init implements tea.Model.
func (pr *PublicRoom) Init() tea.Cmd {
	return nil
}

// getCode returns the room code from the text input.
func (pr *PublicRoom) getCode() string {
	return pr.codeInput.Value()
}

// SetRoomCode is called when the server creates or joins a room.
func (pr *PublicRoom) SetRoomCode(code string) tea.Cmd {
	pr.roomCode = code
	pr.inRoom = true
	pr.codeInput.SetValue("")
	pr.codeInput.Blur()
	pr.resetButtons()
	pr.generateQR()
	return nil
}

// SetJoinMode prepares the component for user to type a room code.
func (pr *PublicRoom) SetJoinMode() tea.Cmd {
	pr.inRoom = false
	pr.roomCode = ""
	pr.qrString = ""
	pr.codeInput.SetValue("")
	pr.resetButtons()
	return pr.codeInput.Focus()
}

// generateQR generates the QR code string for the current room code.
// Uses half-block characters (▀▄█) for compact rendering that fits within
// the dialog width.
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
		Writer:     &buf,
		Level:      qrterminal.L,
		HalfBlocks: true,
		QuietZone:  1,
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

// center renders text centered within the content width.
func (pr *PublicRoom) center(text string, width int) string {
	return lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Center).
		MaxWidth(width).
		Render(text)
}

// viewInRoom renders when we're in a room (QR + code visible).
func (pr *PublicRoom) viewInRoom() string {
	var sb strings.Builder
	// boxStyle uses Padding(0,1) which takes 2 chars from the width.
	contentWidth := DialogContentWidthWide - 2

	// QR code section (centered)
	if pr.qrString != "" {
		qrLines := strings.Split(strings.TrimRight(pr.qrString, "\n"), "\n")
		for _, line := range qrLines {
			sb.WriteString(pr.center(line, contentWidth))
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	// Room code as large spaced characters
	codeLine := strings.Join(strings.Split(strings.ToUpper(pr.roomCode), ""), "   ")
	sb.WriteString(pr.center(codeLine, contentWidth))
	sb.WriteString("\n\n")

	// Instruction text
	inviteText := "Input this room ID on another\ndevice or scan the QR-code."
	sb.WriteString(pr.center(inviteText, contentWidth))
	sb.WriteString("\n\n")

	// "OR" horizontal divider
	sb.WriteString(pr.renderDivider(contentWidth))
	sb.WriteString("\n\n")

	// Input boxes in a single horizontal row
	sb.WriteString(pr.center(pr.renderInputBoxes(), contentWidth))
	sb.WriteString("\n\n")

	joinHint := "Enter room ID from another\ndevice to join room."
	sb.WriteString(pr.center(joinHint, contentWidth))
	sb.WriteString("\n\n")

	// Horizontal action buttons
	sb.WriteString(pr.center(pr.renderButtons(), contentWidth))

	return sb.String()
}

// viewJoinMode renders when user is typing a room code (no QR).
func (pr *PublicRoom) viewJoinMode() string {
	var sb strings.Builder
	contentWidth := DialogContentWidthWide - 2

	// Input boxes in a single horizontal row
	sb.WriteString(pr.center(pr.renderInputBoxes(), contentWidth))
	sb.WriteString("\n\n")

	hint := "Enter room ID from another\ndevice to join room."
	sb.WriteString(pr.center(hint, contentWidth))
	sb.WriteString("\n\n")

	// Horizontal action buttons
	sb.WriteString(pr.center(pr.renderButtons(), contentWidth))

	return sb.String()
}

// renderDivider renders a horizontal line with centered "OR" text.
func (pr *PublicRoom) renderDivider(width int) string {
	label := "\u00a0OR\u00a0"
	lineLen := width - lipgloss.Width(label)
	if lineLen < 2 {
		return pr.center(label, width)
	}
	left := lineLen / 2
	right := lineLen - left

	dimStyle := lipgloss.NewStyle().Foreground(pr.theme.Dim).Inline(true)
	return dimStyle.Render(strings.Repeat("─", left) + label + strings.Repeat("─", right))
}

// renderInputBoxes renders the 5 character input boxes in a single horizontal row.
func (pr *PublicRoom) renderInputBoxes() string {
	val := pr.codeInput.Value()
	var boxes []string
	for i := 0; i < 5; i++ {
		ch := " "
		if i < len(val) {
			ch = string(val[i])
		}
		box := lipgloss.NewStyle().
			Width(4).
			Align(lipgloss.Center).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(pr.theme.Border).
			Render(ch)
		boxes = append(boxes, box)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, boxes...)
}

// renderButtons renders the action buttons in a horizontal row.
func (pr *PublicRoom) renderButtons() string {
	labels := pr.buttons()
	btnWidth := 14

	normalStyle := lipgloss.NewStyle().
		Width(btnWidth).
		Align(lipgloss.Center).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(pr.theme.Border).
		Foreground(pr.theme.Dim)

	focusedStyle := lipgloss.NewStyle().
		Width(btnWidth).
		Align(lipgloss.Center).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(pr.theme.Primary).
		Foreground(pr.theme.Text).
		Bold(true)

	var rendered []string
	for i, label := range labels {
		if i == pr.buttonIdx {
			rendered = append(rendered, focusedStyle.Render(label))
		} else {
			rendered = append(rendered, normalStyle.Render(label))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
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
// Esc returns ActionClose. Enter activates the focused button.
// Left/right/h/l navigate between buttons; j/k also navigate buttons.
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

		// In join mode: route typed characters to the code input.
		if !pr.inRoom {
			key := msg.Key()
			if key.Text != "" {
				if len(pr.codeInput.Value()) < 5 {
					pr.codeInput.SetValue(pr.codeInput.Value() + key.Text)
				}
				return nil, nil
			}
			if msg.String() == "backspace" {
				val := pr.codeInput.Value()
				if len(val) > 0 {
					pr.codeInput.SetValue(val[:len(val)-1])
				}
				return nil, nil
			}
		}

		numButtons := len(pr.buttons())
		switch msg.String() {
		case "tab", "right", "l":
			pr.buttonIdx = (pr.buttonIdx + 1) % numButtons
			pr.action = pr.buttonActions()[pr.buttonIdx]
			return nil, nil
		case "shift+tab", "left", "h":
			pr.buttonIdx = (pr.buttonIdx - 1 + numButtons) % numButtons
			pr.action = pr.buttonActions()[pr.buttonIdx]
			return nil, nil
		case "j":
			// In the old layout j navigated down; map to right.
			if pr.inRoom {
				pr.buttonIdx = (pr.buttonIdx + 1) % numButtons
				pr.action = pr.buttonActions()[pr.buttonIdx]
				return nil, nil
			}
		case "k":
			if pr.inRoom {
				pr.buttonIdx = (pr.buttonIdx - 1 + numButtons) % numButtons
				pr.action = pr.buttonActions()[pr.buttonIdx]
				return nil, nil
			}
		case "enter":
			return pr.resolveAction(), nil
		}
	}

	return nil, nil
}

// resolveAction maps the selected action to an Action type.
func (pr *PublicRoom) resolveAction() Action {
	switch pr.action {
	case prActionLeave:
		return ActionLeaveRoom{}
	case prActionCreate:
		return ActionCreateRoom{}
	case prActionJoin:
		code := pr.getCode()
		if len(code) == 5 {
			return ActionJoinRoom{RoomCode: code}
		}
		// Not enough chars, stay open.
		return nil
	default:
		return ActionClose{}
	}
}

// Render implements Dialog. It renders the public room content for the given
// viewport dimensions.
func (pr *PublicRoom) Render(width, height int) string {
	pr.width = width
	pr.height = height
	return pr.theme.boxStyle(DialogContentWidthWide).Render(pr.View())
}
