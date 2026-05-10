package tui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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

// StatusLine is an imperative component that renders the two-line identity
// and discovery status above the peer list.
// It follows the crush pattern: no tea.Model, no Update(), no callbacks.
// The main app.Update() calls imperative methods directly.
type StatusLine struct {
	displayName      string
	deviceName       string
	connection       ConnectionStatus
	discovery        DiscoveryState
	publicRoomCode   string
	hasPairedDevices bool
	editMode         bool
	editInput        textinput.Model
	theme            Theme
}

// NewStatusLine creates a new StatusLine with the given theme.
func NewStatusLine(theme Theme) *StatusLine {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = 50
	return &StatusLine{
		connection: StatusDisconnected,
		discovery:  DiscoveryNone,
		editInput:  ti,
		theme:      theme,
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

// SetHasPairedDevices updates whether the user has paired devices.
func (s *StatusLine) SetHasPairedDevices(has bool) {
	s.hasPairedDevices = has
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

// Render renders the status line as a two-line layout:
//
//	Line 1: DisplayName (DeviceName)
//	Line 2: You can be discovered [on this network] [in room ABCDE]
//
// When in edit mode, line 2 shows the edit prompt instead.
// When not connected, line 2 shows the connection status.
func (s *StatusLine) Render(width int) string {
	// --- Line 1: identity ---
	displayName := s.displayName
	if displayName == "" {
		displayName = "Unknown"
	}

	identity := displayName
	if s.deviceName != "" {
		identity = displayName + " (" + s.deviceName + ")"
	}

	maxNameLen := 40
	if width > 0 && width < maxNameLen {
		maxNameLen = width
	}
	if lipgloss.Width(identity) > maxNameLen {
		if maxNameLen < 4 {
			maxNameLen = 4
		}
		runes := []rune(identity)
		for i := len(runes); i > 0; i-- {
			truncated := string(runes[:i])
			if lipgloss.Width(truncated+"...") <= maxNameLen {
				identity = truncated + "..."
				break
			}
		}
	}

	line1 := identity

	// --- Line 2: discovery / status / edit ---
	var line2 string

	if s.editMode {
		line2 = fmt.Sprintf("> %s_", s.editInput.Value())
	} else {
		switch s.connection {
		case StatusConnected:
			networkBadge := lipgloss.NewStyle().
				Foreground(s.theme.NetworkBlue).
				Render("on this network")

			line2 = "You can be discovered " + networkBadge
			if s.publicRoomCode != "" {
				roomBadge := lipgloss.NewStyle().
					Foreground(s.theme.RoomYellow).
					Render("in room " + strings.ToUpper(s.publicRoomCode))
				line2 += " " + roomBadge
			}
			if s.hasPairedDevices {
				pairedBadge := lipgloss.NewStyle().
					Foreground(s.theme.Primary).
					Render("by paired devices")
				line2 += " " + pairedBadge
			}
		case StatusConnecting:
			line2 = "○ Connecting..."
		case StatusReconnecting:
			line2 = "◌ Reconnecting..."
		default:
			line2 = "○ Disconnected"
		}
	}

	return line1 + "\n" + line2
}
