package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// TextSendDialogID is the unique identifier for TextSend dialogs.
const TextSendDialogID = "text-send"

// TextSend is a dialog for composing text messages to a peer using huh forms.
type TextSend struct {
	theme    Theme
	peerName string
	peerID   string
	form     *huh.Form
	text     string
	confirm  bool
}

// NewTextSend creates a new TextSend component.
func NewTextSend(theme Theme, peerID, peerName string) *TextSend {
	ts := &TextSend{
		theme:    theme,
		peerName: peerName,
		peerID:   peerID,
	}
	ts.form = huh.NewForm(
		huh.NewGroup(
			huh.NewText().
				Title(fmt.Sprintf("Send text to %s", peerName)).
				Value(&ts.text).
				CharLimit(10000).
				Lines(6).
				Key("text"),
			huh.NewConfirm().
				Affirmative("Send").
				Negative("Cancel").
				Value(&ts.confirm).
				Key("confirm"),
		),
	).WithShowHelp(false)
	// Prevent form from quitting the program on submit/cancel.
	ts.form.SubmitCmd = nil
	ts.form.CancelCmd = nil
	return ts
}

// Init initializes the text send form.
func (ts *TextSend) Init() tea.Cmd {
	return ts.form.Init()
}

// ID implements Dialog.
func (ts *TextSend) ID() string {
	return TextSendDialogID
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (ts *TextSend) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return ActionClose{}, nil
		}
	}

	m, cmd := ts.form.Update(msg)
	if f, ok := m.(*huh.Form); ok {
		ts.form = f
	}

	// Drain internal huh commands.
	for cmd != nil && ts.form.State != huh.StateCompleted && ts.form.State != huh.StateAborted {
		next := cmd()
		if next == nil {
			break
		}
		m, cmd = ts.form.Update(next)
		if f, ok := m.(*huh.Form); ok {
			ts.form = f
		}
	}

	if ts.form.State == huh.StateCompleted {
		text := strings.TrimSpace(ts.text)
		if ts.confirm && text != "" {
			return ActionSendText{Text: text}, nil
		}
		return ActionClose{}, nil
	}

	if ts.form.State == huh.StateAborted {
		return ActionClose{}, nil
	}

	return nil, nil
}

// Update forwards non-key messages to the huh form for internal state management.
func (ts *TextSend) Update(msg tea.Msg) (*TextSend, tea.Cmd) {
	m, cmd := ts.form.Update(msg)
	if f, ok := m.(*huh.Form); ok {
		ts.form = f
	}
	return ts, cmd
}

// Render implements Dialog.
func (ts *TextSend) Render(width, height int) string {
	return ts.view()
}

// view renders the TextSend dialog content.
func (ts *TextSend) view() string {
	return ts.theme.boxStyle(DialogContentWidthWide).Render(ts.form.View())
}
