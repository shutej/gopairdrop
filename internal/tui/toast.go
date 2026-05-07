package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ToastItem is a single toast notification.
type ToastItem struct {
	ID      int
	Text    string
	Role    MessageRole
	Expires time.Time
}

// Toast manages auto-dismissing notifications.
type Toast struct {
	theme    Theme
	items    []ToastItem
	nextID   int
	maxItems int
}

// NewToast creates a new Toast manager.
func NewToast() *Toast {
	return &Toast{
		maxItems: 3,
	}
}

// SetTheme updates the theme used for rendering.
func (t *Toast) SetTheme(theme Theme) {
	t.theme = theme
}

// Add adds a toast and returns a command that fires ToastExpiredMsg after duration.
func (t *Toast) Add(text string, role MessageRole, duration time.Duration) tea.Cmd {
	id := t.nextID
	t.nextID++
	item := ToastItem{
		ID:      id,
		Text:    text,
		Role:    role,
		Expires: time.Now().Add(duration),
	}
	t.items = append(t.items, item)

	// Trim oldest if over max.
	if len(t.items) > t.maxItems {
		t.items = t.items[len(t.items)-t.maxItems:]
	}

	return tea.Tick(duration, func(time.Time) tea.Msg {
		return ToastExpiredMsg{ID: id}
	})
}

// HandleExpired removes the toast with the given ID.
func (t *Toast) HandleExpired(id int) {
	for i, item := range t.items {
		if item.ID == id {
			t.items = append(t.items[:i], t.items[i+1:]...)
			return
		}
	}
}

// View renders the visible toasts for the given width.
func (t *Toast) View(width int) string {
	if len(t.items) == 0 {
		return ""
	}

	var lines []string
	for _, item := range t.items {
		color := t.theme.roleColor(item.Role)
		style := lipgloss.NewStyle().
			Padding(0, 1).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(color).
			Foreground(color)

		maxW := width / 2
		if maxW < 20 {
			maxW = 20
		}
		text := item.Text
		if len(text) > maxW-4 {
			text = text[:maxW-7] + "..."
		}
		rendered := style.MaxWidth(maxW).Render(fmt.Sprintf(" %s ", text))
		lines = append(lines, rendered)
	}

	return strings.Join(lines, "\n")
}

// Len returns the number of active toasts.
func (t *Toast) Len() int {
	return len(t.items)
}
