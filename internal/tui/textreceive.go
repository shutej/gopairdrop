package tui

import (
	"fmt"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"
)

// urlPattern matches http(s) URLs in text for highlighting.
var urlPattern = regexp.MustCompile(`https?://[^\s<>"` + "`" + `\x00-\x1f]+`)

const (
	// TextReceiveDialogID is the unique identifier for TextReceive dialogs.
	TextReceiveDialogID = "text-receive"

	trActionClose = "close"
	trActionCopy  = "copy"
)

// TextReceive displays a received text message.
type TextReceive struct {
	theme    Theme
	peerName string
	text     string
	viewport viewport.Model
	width    int
	height   int
	copied   bool // true after successful copy, for button label feedback

	form   *huh.Form
	choice string
}

// NewTextReceive creates a new TextReceive dialog.
func NewTextReceive(theme Theme, peerName, text string) *TextReceive {
	vp := viewport.New()
	vp.SoftWrap = true
	vp.SetContent(highlightURLs(text, theme))

	tr := &TextReceive{
		theme:    theme,
		peerName: peerName,
		text:     text,
		viewport: vp,
	}
	tr.buildForm()
	return tr
}

func (tr *TextReceive) buildForm() {
	copyLabel := "Copy"
	if tr.copied {
		copyLabel = "Copied!"
	}
	tr.choice = trActionClose
	tr.form = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Options(
					huh.NewOption("Close", trActionClose),
					huh.NewOption(copyLabel, trActionCopy),
				).
				Value(&tr.choice),
		),
	).WithShowHelp(false)
	tr.form.SubmitCmd = nil
	tr.form.CancelCmd = nil
	tr.form.Init()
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
		boxWidth := tr.theme.clampDialogWidth(DialogContentWidth, msg.Width)
		contentWidth := tr.theme.boxContentWidth(boxWidth)
		tr.viewport.SetWidth(contentWidth)
		chromeLines := 6 // title + gaps + form
		vpHeight := msg.Height - chromeLines
		if vpHeight < 3 {
			vpHeight = 3
		}
		tr.viewport.SetHeight(vpHeight)
		return nil, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "down", "pgup", "pgdown":
			tr.viewport, _ = tr.viewport.Update(msg)
			return nil, nil
		case "c":
			return tr.copyAndReturn(), nil
		case "esc":
			return ActionClose{}, nil
		}
	}

	// Delegate to huh form.
	model, cmd := tr.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		tr.form = f
	}

	for cmd != nil && tr.form.State != huh.StateCompleted && tr.form.State != huh.StateAborted {
		next := cmd()
		if next == nil {
			break
		}
		model, cmd = tr.form.Update(next)
		if f, ok := model.(*huh.Form); ok {
			tr.form = f
		}
	}

	if tr.form.State == huh.StateCompleted {
		return tr.resolveAction(), nil
	}
	if tr.form.State == huh.StateAborted {
		return ActionClose{}, nil
	}

	return nil, nil
}

// resolveAction maps the selected choice to an Action type.
func (tr *TextReceive) resolveAction() Action {
	switch tr.choice {
	case trActionCopy:
		return tr.copyAndReturn()
	default:
		return ActionClose{}
	}
}

// copyAndReturn writes the text to the system clipboard and returns ActionCopyText.
func (tr *TextReceive) copyAndReturn() Action {
	_ = clipboard.WriteAll(tr.text)
	tr.copied = true
	return ActionCopyText{Text: tr.text}
}

// Update forwards non-key messages to the huh form for internal state management.
func (tr *TextReceive) Update(msg tea.Msg) (*TextReceive, tea.Cmd) {
	model, cmd := tr.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		tr.form = f
	}
	return tr, cmd
}

// Render implements Dialog.
func (tr *TextReceive) Render(width, height int) string {
	tr.width = width
	tr.height = height
	boxWidth := tr.theme.clampDialogWidth(DialogContentWidth, width)
	contentWidth := tr.theme.boxContentWidth(boxWidth)
	tr.viewport.SetWidth(contentWidth)
	chromeLines := 6 // title + gaps + form
	vpHeight := height - chromeLines
	if vpHeight < 3 {
		vpHeight = 3
	}
	tr.viewport.SetHeight(vpHeight)
	return tr.view()
}

// view renders the TextReceive dialog content.
func (tr *TextReceive) view() string {
	var sb strings.Builder

	title := fmt.Sprintf("Message from %s", truncate(tr.peerName, 25))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")

	// Text content via viewport (handles scrolling).
	sb.WriteString(tr.viewport.View() + "\n\n")

	// Action select via huh form.
	sb.WriteString(tr.form.View())

	boxWidth := tr.theme.clampDialogWidth(DialogContentWidth, tr.width)
	return tr.theme.boxStyle(boxWidth).Render(sb.String())
}
