package tui

import (
	"fmt"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"
)

// urlPattern matches http(s) URLs in text for highlighting.
var urlPattern = regexp.MustCompile(`https?://[^\s<>"` + "`" + `\x00-\x1f]+`)

// TextReceiveDialogID is the unique identifier for TextReceive dialogs.
const TextReceiveDialogID = "text-receive"

// TextReceive displays a received text message.
type TextReceive struct {
	theme    Theme
	peerName string
	text     string
	viewport viewport.Model
	focusBtn int // 0=close, 1=copy
	width    int
	height   int
	copied   bool // true after successful copy, for button label feedback
}

// NewTextReceive creates a new TextReceive dialog.
func NewTextReceive(theme Theme, peerName, text string) *TextReceive {
	vp := viewport.New()
	vp.SoftWrap = true
	vp.SetContent(highlightURLs(text, theme))

	return &TextReceive{
		theme:    theme,
		peerName: peerName,
		text:     text,
		viewport: vp,
	}
}

// highlightURLs applies underline styling to URLs found in text.
func highlightURLs(text string, theme Theme) string {
	urlStyle := lipgloss.NewStyle().
		Foreground(theme.Primary).
		Underline(true)

	return urlPattern.ReplaceAllStringFunc(text, func(u string) string {
		return urlStyle.Render(u)
	})
}

// ID implements Dialog.
func (tr *TextReceive) ID() string {
	return TextReceiveDialogID
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (tr *TextReceive) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tr.width = msg.Width
		tr.height = msg.Height
		tr.viewport.SetWidth(min(msg.Width-8, 42))
		tr.viewport.SetHeight(min(msg.Height-10, 8))
		return nil, nil
	case tea.KeyPressMsg:
		return tr.handleKey(msg), nil
	}
	return nil, nil
}

func (tr *TextReceive) handleKey(msg tea.KeyPressMsg) Action {
	switch msg.String() {
	case "tab", "shift+tab":
		tr.focusBtn = (tr.focusBtn + 1) % 2
	case "enter":
		if tr.focusBtn == 0 {
			return ActionClose{}
		} else if tr.focusBtn == 1 {
			return tr.copyAndReturn()
		}
	case "c":
		return tr.copyAndReturn()
	case "esc":
		return ActionClose{}
	case "up", "down", "pgup", "pgdown":
		tr.viewport, _ = tr.viewport.Update(msg)
	}
	return nil
}

// copyAndReturn writes the text to the system clipboard and returns ActionCopyText.
func (tr *TextReceive) copyAndReturn() Action {
	_ = clipboard.WriteAll(tr.text)
	tr.copied = true
	return ActionCopyText{Text: tr.text}
}

// HandleMouseClick handles a mouse click at component-relative coordinates.
// Returns an Action if the click was consumed, nil otherwise.
func (tr *TextReceive) HandleMouseClick(x, y int) Action {
	hit := DialogButtonHitTest(tr.view(), 2, DialogContentWidth-2, x, y, boxContentOffset, 1)
	switch hit {
	case 0:
		return ActionClose{}
	case 1:
		return tr.copyAndReturn()
	}
	return nil
}

// Render implements Dialog.
func (tr *TextReceive) Render(width, height int) string {
	tr.width = width
	tr.height = height
	tr.viewport.SetWidth(min(width-8, 42))
	tr.viewport.SetHeight(min(height-10, 8))
	return tr.view()
}

// view renders the TextReceive dialog content.
func (tr *TextReceive) view() string {
	var sb strings.Builder

	title := fmt.Sprintf("Message from %s", truncate(tr.peerName, 25))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")

	// Text content via viewport (handles scrolling).
	sb.WriteString(tr.viewport.View() + "\n\n")

	// Buttons
	closeBtn := Button{Label: "CLOSE", Active: tr.focusBtn == 0}
	copyLabel := "COPY"
	if tr.copied {
		copyLabel = "COPIED!"
	}
	copyBtn := Button{Label: copyLabel, Active: tr.focusBtn == 1}
	sb.WriteString(Buttons([]Button{closeBtn, copyBtn}, tr.theme.Buttons, DialogContentWidth-2))

	return tr.theme.boxStyle(DialogContentWidth).Render(sb.String())
}
