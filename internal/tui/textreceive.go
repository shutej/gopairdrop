package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// TextReceive displays a received text message.
type TextReceive struct {
	theme    Theme
	peerName string
	text     string
	viewport viewport.Model
	focusBtn int // 0=close, 1=copy
	width    int
	height   int

	OnClose func()
	OnCopy  func(text string)
}

// NewTextReceive creates a new TextReceive dialog.
func NewTextReceive(theme Theme, peerName, text string) *TextReceive {
	vp := viewport.New()
	vp.SoftWrap = true
	vp.SetContent(text)

	return &TextReceive{
		theme:    theme,
		peerName: peerName,
		text:     text,
		viewport: vp,
	}
}

// Update handles messages for TextReceive.
func (tr *TextReceive) Update(msg tea.Msg) (*TextReceive, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tr.width = msg.Width
		tr.height = msg.Height
		tr.viewport.SetWidth(min(msg.Width-8, 42))
		tr.viewport.SetHeight(min(msg.Height-10, 8))
		return tr, nil
	case tea.KeyPressMsg:
		return tr.handleKey(msg)
	}
	return tr, nil
}

func (tr *TextReceive) handleKey(msg tea.KeyPressMsg) (*TextReceive, tea.Cmd) {
	switch msg.String() {
	case "tab", "shift+tab":
		tr.focusBtn = (tr.focusBtn + 1) % 2
	case "enter":
		if tr.focusBtn == 0 && tr.OnClose != nil {
			tr.OnClose()
		} else if tr.focusBtn == 1 && tr.OnCopy != nil {
			tr.OnCopy(tr.text)
		}
	case "c":
		if tr.OnCopy != nil {
			tr.OnCopy(tr.text)
		}
	case "esc":
		if tr.OnClose != nil {
			tr.OnClose()
		}
	case "up", "down":
		var cmd tea.Cmd
		tr.viewport, cmd = tr.viewport.Update(msg)
		return tr, cmd
	}
	return tr, nil
}

// View renders the TextReceive dialog.
func (tr *TextReceive) View() string {
	const contentWidth = 44

	var sb strings.Builder

	title := fmt.Sprintf("Message from %s", truncate(tr.peerName, 25))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")

	// Text content
	sb.WriteString(tr.viewport.View() + "\n\n")

	// Buttons
	closeBtn := Button{Label: "CLOSE", Active: tr.focusBtn == 0}
	copyBtn := Button{Label: "COPY", Active: tr.focusBtn == 1}
	sb.WriteString(Buttons([]Button{closeBtn, copyBtn}, tr.theme.Buttons, contentWidth-2))

	return tr.theme.boxStyle(contentWidth).Render(sb.String())
}
