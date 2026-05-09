package tui

import (
	"bytes"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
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
//   - "OR" divider
//   - 5-character input boxes (visual rendering from single textinput)
//   - Action select (Close / Create|Leave / Join)
type PublicRoom struct {
	theme    Theme
	roomCode string
	qrString string

	codeInput textinput.Model
	form      *huh.Form
	action    string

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
	}

	pr.initInput()
	pr.buildJoinForm()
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

func (pr *PublicRoom) buildJoinForm() {
	pr.action = prActionClose
	pr.form = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Options(
					huh.NewOption("Close", prActionClose),
					huh.NewOption("Create", prActionCreate),
					huh.NewOption("Join", prActionJoin),
				).
				Value(&pr.action),
		),
	).WithShowHelp(false)
	pr.form.SubmitCmd = nil
	pr.form.CancelCmd = nil
	pr.form.Init()
}

func (pr *PublicRoom) buildInRoomForm() {
	pr.action = prActionClose
	pr.form = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Options(
					huh.NewOption("Close", prActionClose),
					huh.NewOption("Leave", prActionLeave),
					huh.NewOption("Join", prActionJoin),
				).
				Value(&pr.action),
		),
	).WithShowHelp(false)
	pr.form.SubmitCmd = nil
	pr.form.CancelCmd = nil
	pr.form.Init()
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
	pr.buildInRoomForm()
	pr.generateQR()
	return nil
}

// SetJoinMode prepares the component for user to type a room code.
func (pr *PublicRoom) SetJoinMode() tea.Cmd {
	pr.inRoom = false
	pr.roomCode = ""
	pr.qrString = ""
	pr.codeInput.SetValue("")
	pr.buildJoinForm()
	return pr.codeInput.Focus()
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

	// Action select
	sb.WriteString(padding)
	sb.WriteString(pr.form.View())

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

	// Action select
	sb.WriteString(padding)
	sb.WriteString(pr.form.View())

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

// renderInputBoxes renders the 5 character input boxes from the single textinput value.
func (pr *PublicRoom) renderInputBoxes() string {
	val := pr.codeInput.Value()
	var sb strings.Builder
	for i := 0; i < 5; i++ {
		if i > 0 {
			sb.WriteString(" ")
		}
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
		sb.WriteString(box)
	}
	return sb.String()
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
// Esc returns ActionClose. Form submissions return ActionClose,
// ActionLeaveRoom, ActionCreateRoom, or ActionJoinRoom.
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
	}

	// Delegate to huh form for action selection.
	return pr.handleFormMsg(msg)
}

func (pr *PublicRoom) handleFormMsg(msg tea.Msg) (Action, tea.Cmd) {
	model, cmd := pr.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		pr.form = f
	}

	for cmd != nil && pr.form.State != huh.StateCompleted && pr.form.State != huh.StateAborted {
		next := cmd()
		if next == nil {
			break
		}
		model, cmd = pr.form.Update(next)
		if f, ok := model.(*huh.Form); ok {
			pr.form = f
		}
	}

	if pr.form.State == huh.StateCompleted {
		return pr.resolveAction(), nil
	}
	if pr.form.State == huh.StateAborted {
		return ActionClose{}, nil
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
		// Not enough chars, rebuild form and stay open.
		if pr.inRoom {
			pr.buildInRoomForm()
		} else {
			pr.buildJoinForm()
		}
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
