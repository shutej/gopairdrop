package tui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// StatusLineResult is returned by HandleKeyPress to communicate actions
// back to the main model without callbacks.
type StatusLineResult int

const (
	// StatusLineNoAction means no action was taken.
	StatusLineNoAction StatusLineResult = iota
	// StatusLineNameSubmitted means the user confirmed a new display name.
	StatusLineNameSubmitted
	// StatusLineEditCanceled means the user canceled editing.
	StatusLineEditCanceled
)

// StatusLine is an imperative component that renders the single-line status bar.
// It follows the crush pattern: no tea.Model, no Update(), no callbacks.
// The main app.Update() calls imperative methods directly.
type StatusLine struct {
	displayName    string
	deviceName     string
	connection     ConnectionStatus
	discovery      DiscoveryState
	publicRoomCode string
	editMode       bool
	editInput      textinput.Model
}

// NewStatusLine creates a new StatusLine.
func NewStatusLine() *StatusLine {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = 50
	return &StatusLine{
		connection: StatusDisconnected,
		discovery:  DiscoveryNone,
		editInput:  ti,
	}
}

// SetConnectionState updates the connection status.
func (s *StatusLine) SetConnectionState(state ConnectionStatus) {
	s.connection = state
}

// SetRoomID updates the public room code and discovery state.
func (s *StatusLine) SetRoomID(id string) {
	s.publicRoomCode = id
	if id != "" {
		s.discovery = DiscoveryPublicRoom
	} else {
		s.discovery = DiscoveryIP
	}
}

// SetEditMode enters or exits display name edit mode.
// When entering edit mode, the edit buffer is cleared.
func (s *StatusLine) SetEditMode(editing bool) {
	s.editMode = editing
	if editing {
		s.editInput.SetValue("")
		s.editInput.Focus()
	} else {
		s.editInput.Blur()
	}
}

// SetDisplayName updates the display name.
func (s *StatusLine) SetDisplayName(name string) {
	s.displayName = name
}

// SetDeviceName updates the device name.
func (s *StatusLine) SetDeviceName(name string) {
	s.deviceName = name
}

// DisplayName returns the current display name.
func (s *StatusLine) DisplayName() string {
	return s.displayName
}

// DeviceName returns the current device name.
func (s *StatusLine) DeviceName() string {
	return s.deviceName
}

// Connection returns the current connection status.
func (s *StatusLine) Connection() ConnectionStatus {
	return s.connection
}

// PublicRoomCode returns the current public room code.
func (s *StatusLine) PublicRoomCode() string {
	return s.publicRoomCode
}

// EditMode returns whether the status line is in edit mode.
func (s *StatusLine) EditMode() bool {
	return s.editMode
}

// EditBuffer returns the current edit buffer contents.
func (s *StatusLine) EditBuffer() string {
	return s.editInput.Value()
}

// SubmittedName returns the trimmed name from the edit buffer.
// Should be called after HandleKeyPress returns StatusLineNameSubmitted.
func (s *StatusLine) SubmittedName() string {
	return strings.TrimSpace(s.editInput.Value())
}

// HandleKeyPress processes a key event when the status line has focus or
// is in edit mode. Returns a StatusLineResult and an optional tea.Cmd.
func (s *StatusLine) HandleKeyPress(msg tea.KeyPressMsg) (StatusLineResult, tea.Cmd) {
	if !s.editMode {
		return StatusLineNoAction, nil
	}

	switch msg.String() {
	case "enter":
		s.editMode = false
		s.editInput.Blur()
		return StatusLineNameSubmitted, nil

	case "esc":
		s.editMode = false
		s.editInput.SetValue("")
		s.editInput.Blur()
		return StatusLineEditCanceled, nil

	default:
		// For printable character keys without Text set, populate it so
		// textinput.Update can insert them.
		if msg.Text == "" && msg.Code > 0 {
			r := rune(msg.Code)
			if unicode.IsPrint(r) {
				msg.Text = string(r)
			}
		}
		// Filter non-printable characters before passing to textinput,
		// which would otherwise let through zero-width chars and convert
		// tabs/newlines to spaces.
		if text := msg.Text; text != "" {
			if r, _ := utf8.DecodeRuneInString(text); !unicode.IsPrint(r) {
				return StatusLineNoAction, nil
			}
		}
		m, cmd := s.editInput.Update(msg)
		s.editInput = m
		return StatusLineNoAction, cmd
	}
}

// Render renders the status line to fit within the given width.
func (s *StatusLine) Render(width int) string {
	displayName := s.displayName
	if displayName == "" {
		displayName = "Unknown"
	}

	identity := displayName
	if s.deviceName != "" {
		identity = displayName + " (" + s.deviceName + ")"
	}

	var statusText string
	switch s.connection {
	case StatusConnected:
		statusText = "● Visible"
	case StatusConnecting:
		statusText = "○ Connecting..."
	case StatusReconnecting:
		statusText = "◌ Reconnecting..."
	default:
		statusText = "○ Disconnected"
	}

	var rightText string
	if s.publicRoomCode != "" {
		rightText = "Visible in room " + strings.ToUpper(s.publicRoomCode)
	} else if s.connection == StatusConnected {
		rightText = "[JOIN...]"
	}

	if s.editMode {
		rightText = fmt.Sprintf("> %s_", s.editInput.Value())
	}

	const sep = "  " // separator between sections

	// Without a valid width, fall back to simple concatenation with a 25-char cap.
	if width <= 0 {
		if runes := []rune(identity); len(runes) > 25 {
			identity = string(runes[:22]) + "..."
		}
		left := identity + sep + statusText
		if rightText != "" {
			return left + sep + rightText
		}
		return left
	}

	// Fixed portion: "  statusText" plus optional "  rightText"
	fixedLen := len(sep) + utf8.RuneCountInString(statusText)
	if rightText != "" {
		fixedLen += len(sep) + utf8.RuneCountInString(rightText)
	}

	// Budget for the identity text: whatever width remains after fixed parts.
	maxNameLen := width - fixedLen
	if maxNameLen < 4 {
		maxNameLen = 4 // minimum: 1 char + "..."
	}
	if maxNameLen > 25 {
		maxNameLen = 25
	}
	if runes := []rune(identity); len(runes) > maxNameLen {
		identity = string(runes[:maxNameLen-3]) + "..."
	}

	left := identity + sep + statusText
	leftRuneLen := utf8.RuneCountInString(left)

	if rightText == "" {
		if leftRuneLen < width {
			return left + strings.Repeat(" ", width-leftRuneLen)
		}
		return string([]rune(left)[:width])
	}

	// Pad between left and right to fill width.
	rightRuneLen := utf8.RuneCountInString(rightText)
	gap := width - leftRuneLen - rightRuneLen
	if gap < utf8.RuneCountInString(sep) {
		gap = utf8.RuneCountInString(sep)
	}
	line := left + strings.Repeat(" ", gap) + rightText

	// Hard-truncate if still too wide.
	if lineRunes := []rune(line); len(lineRunes) > width {
		line = string(lineRunes[:width])
	}
	return line
}
