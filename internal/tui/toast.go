package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// DefaultToastTTL is the default time-to-live for toast messages.
const DefaultToastTTL = 5 * time.Second

// Toast is a single-message status bar notification. Newest message wins;
// setting a new message replaces the previous one. Messages auto-clear
// after a TTL via tea.Tick.
type Toast struct {
	theme Theme
	text  string
	role  ToastRole
	seq   int // Monotonic counter to ignore stale clear commands.
}

// NewToast creates a new Toast.
func NewToast() *Toast {
	return &Toast{}
}

// SetTheme updates the theme used for rendering.
func (t *Toast) SetTheme(theme Theme) {
	t.theme = theme
}

// SetMessage sets the current toast message and returns a tea.Cmd that will
// fire ToastExpiredMsg after the given TTL. Calling SetMessage again before
// the TTL expires replaces the message; the old timer's ToastExpiredMsg will
// be ignored because its sequence number won't match.
func (t *Toast) SetMessage(text string, role ToastRole) tea.Cmd {
	t.text = text
	t.role = role
	t.seq++
	seq := t.seq
	return tea.Tick(DefaultToastTTL, func(time.Time) tea.Msg {
		return ToastExpiredMsg{Seq: seq}
	})
}

// Clear removes the current message.
func (t *Toast) Clear() {
	t.text = ""
}

// HandleExpired clears the message only if the sequence number matches,
// preventing a stale timer from clearing a newer message.
func (t *Toast) HandleExpired(seq int) {
	if seq == t.seq {
		t.Clear()
	}
}

// Render renders the toast as a single styled line for the given terminal width.
// Returns an empty string when there is no active message.
func (t *Toast) Render(width int) string {
	if t.text == "" {
		return ""
	}

	fg := t.theme.toastRoleColor(t.role)
	style := lipgloss.NewStyle().
		Foreground(fg).
		Width(width).
		Padding(0, 1)

	usableWidth := width - style.GetHorizontalFrameSize()
	if usableWidth < 1 {
		usableWidth = 1
	}
	displayText := truncate(t.text, usableWidth)

	return style.Render(displayText)
}
