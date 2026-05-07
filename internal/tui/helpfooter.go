package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// KeyBinding describes a single keyboard shortcut for the help footer.
type KeyBinding struct {
	Key  string
	Desc string
}

// HelpFooter renders context-sensitive keyboard shortcuts.
// We use a custom implementation rather than bubbles/v2/help because the
// project doesn't use key.Binding throughout, and the state-based binding
// dispatch is application-specific logic that would exist regardless.
type HelpFooter struct {
	theme Theme
	width int
}

// NewHelpFooter creates a new HelpFooter.
func NewHelpFooter() *HelpFooter {
	return &HelpFooter{}
}

// SetTheme updates the theme used for rendering.
func (h *HelpFooter) SetTheme(theme Theme) {
	h.theme = theme
}

// SetWidth updates the available width.
func (h *HelpFooter) SetWidth(w int) {
	h.width = w
}

// View renders the help footer for the given state.
func (h *HelpFooter) View(state State, popoverVisible bool) string {
	bindings := h.bindingsForState(state, popoverVisible)
	if len(bindings) == 0 {
		return ""
	}

	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(h.theme.Text)
	descStyle := lipgloss.NewStyle().Foreground(h.theme.Dim)
	sepStyle := lipgloss.NewStyle().Foreground(h.theme.Border)

	var parts []string
	for _, b := range bindings {
		parts = append(parts, keyStyle.Render(b.Key)+" "+descStyle.Render(b.Desc))
	}

	sep := sepStyle.Render(" │ ")
	line := strings.Join(parts, sep)

	// Truncate if wider than terminal (use visual width, not byte length).
	if h.width > 0 && lipgloss.Width(line) > h.width {
		line = lipgloss.NewStyle().MaxWidth(h.width).Render(line)
	}

	return line
}

func (h *HelpFooter) bindingsForState(state State, popoverVisible bool) []KeyBinding {
	if popoverVisible {
		return []KeyBinding{
			{Key: "Tab", Desc: "Switch"},
			{Key: "Enter", Desc: "Confirm"},
			{Key: "Esc", Desc: "Close"},
		}
	}

	switch state {
	case StatePeerList:
		return []KeyBinding{
			{Key: "↑↓", Desc: "Navigate"},
			{Key: "Enter", Desc: "Send file"},
			{Key: "t", Desc: "Text"},
			{Key: "p", Desc: "Pair"},
			{Key: "j", Desc: "Room"},
			{Key: "q", Desc: "Quit"},
		}
	case StateFilePicker:
		return []KeyBinding{
			{Key: "↑↓", Desc: "Navigate"},
			{Key: "Enter", Desc: "Select"},
			{Key: "Space", Desc: "Toggle"},
			{Key: "s", Desc: "Send"},
			{Key: "Esc", Desc: "Cancel"},
		}
	case StateTransferRequest:
		return []KeyBinding{
			{Key: "Tab", Desc: "Switch"},
			{Key: "Enter", Desc: "Confirm"},
			{Key: "Esc", Desc: "Reject"},
		}
	case StateTransferProgress:
		return []KeyBinding{
			{Key: "Esc", Desc: "Cancel"},
		}
	case StateTransferComplete:
		return []KeyBinding{
			{Key: "Tab", Desc: "Switch"},
			{Key: "Enter", Desc: "Confirm"},
			{Key: "Esc", Desc: "Close"},
		}
	case StateTextSend:
		return []KeyBinding{
			{Key: "Ctrl+Enter", Desc: "Send"},
			{Key: "Esc", Desc: "Cancel"},
		}
	case StateTextReceive:
		return []KeyBinding{
			{Key: "c", Desc: "Copy"},
			{Key: "Esc", Desc: "Close"},
		}
	case StatePairing:
		return []KeyBinding{
			{Key: "Tab", Desc: "Switch"},
			{Key: "Enter", Desc: "Confirm"},
			{Key: "Esc", Desc: "Cancel"},
		}
	case StatePairedDevices:
		return []KeyBinding{
			{Key: "↑↓", Desc: "Navigate"},
			{Key: "a", Desc: "Auto-accept"},
			{Key: "d", Desc: "Unpair"},
			{Key: "Esc", Desc: "Close"},
		}
	case StatePublicRoom:
		return []KeyBinding{
			{Key: "Tab", Desc: "Switch"},
			{Key: "Enter", Desc: "Confirm"},
			{Key: "Esc", Desc: "Cancel"},
		}
	default:
		return []KeyBinding{
			{Key: "Esc", Desc: "Back"},
			{Key: "q", Desc: "Quit"},
		}
	}
}
