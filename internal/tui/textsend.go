package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// TextSend is a dialog for composing text messages to a peer.
type TextSend struct {
	theme    Theme
	peerName string
	peerID   string
	textarea textarea.Model
	focusBtn int // 0=textarea, 1=send, 2=cancel
	width    int
	height   int

	OnSend   func(text string)
	OnCancel func()
}

// NewTextSend creates a new TextSend component.
func NewTextSend(theme Theme, peerID, peerName string) *TextSend {
	ta := textarea.New()
	ta.Placeholder = "Type your message here..."
	ta.CharLimit = 4096
	ta.ShowLineNumbers = false
	ta.Focus()

	return &TextSend{
		theme:    theme,
		peerName: peerName,
		peerID:   peerID,
		textarea: ta,
	}
}

// Update handles messages for TextSend.
func (ts *TextSend) Update(msg tea.Msg) (*TextSend, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		ts.width = msg.Width
		ts.height = msg.Height
		ts.textarea.SetWidth(min(msg.Width-8, 42))
		ts.textarea.SetHeight(min(msg.Height-10, 6))
		return ts, nil
	case tea.KeyPressMsg:
		return ts.handleKey(msg)
	}

	// Delegate to textarea if it has focus.
	if ts.focusBtn == 0 {
		var cmd tea.Cmd
		ts.textarea, cmd = ts.textarea.Update(msg)
		return ts, cmd
	}

	return ts, nil
}

func (ts *TextSend) handleKey(msg tea.KeyPressMsg) (*TextSend, tea.Cmd) {
	switch msg.String() {
	case "ctrl+enter":
		text := strings.TrimSpace(ts.textarea.Value())
		if text != "" && ts.OnSend != nil {
			ts.OnSend(text)
		}
		return ts, nil
	case "esc":
		if ts.OnCancel != nil {
			ts.OnCancel()
		}
		return ts, nil
	case "tab":
		ts.focusBtn = (ts.focusBtn + 1) % 3
		if ts.focusBtn == 0 {
			ts.textarea.Focus()
		} else {
			ts.textarea.Blur()
		}
		return ts, nil
	case "shift+tab":
		ts.focusBtn = (ts.focusBtn + 2) % 3
		if ts.focusBtn == 0 {
			ts.textarea.Focus()
		} else {
			ts.textarea.Blur()
		}
		return ts, nil
	case "enter":
		// If a button has focus, activate it.
		if ts.focusBtn == 1 {
			text := strings.TrimSpace(ts.textarea.Value())
			if text != "" && ts.OnSend != nil {
				ts.OnSend(text)
			}
			return ts, nil
		}
		if ts.focusBtn == 2 {
			if ts.OnCancel != nil {
				ts.OnCancel()
			}
			return ts, nil
		}
	}

	// Pass to textarea if it has focus.
	if ts.focusBtn == 0 {
		var cmd tea.Cmd
		ts.textarea, cmd = ts.textarea.Update(msg)
		return ts, cmd
	}

	return ts, nil
}

// View renders the TextSend dialog.
func (ts *TextSend) View() string {
	const contentWidth = 44

	var sb strings.Builder

	title := fmt.Sprintf("Send Text to %s", truncate(ts.peerName, 25))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")

	// Textarea
	sb.WriteString(ts.textarea.View() + "\n\n")

	// Buttons
	sendBtn := Button{Label: "SEND", Active: ts.focusBtn == 1}
	cancelBtn := Button{Label: "CANCEL", Active: ts.focusBtn == 2}
	sb.WriteString(Buttons([]Button{sendBtn, cancelBtn}, ts.theme.Buttons, contentWidth-2))

	return ts.theme.boxStyle(contentWidth).Render(sb.String())
}
