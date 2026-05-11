package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// RenameDialogID is the unique identifier for Rename dialogs.
const RenameDialogID = "rename"

// ActionSetDisplayName signals that the user submitted a new display name.
type ActionSetDisplayName struct{ Name string }

// RenameDialog is a dialog for changing the user's display name using a
// single-line huh input, styled consistently with the other dialogs.
type RenameDialog struct {
	theme  Theme
	form   *huh.Form
	name   string
	submit bool
	width  int
	height int
}

// NewRenameDialog creates a new RenameDialog.
func NewRenameDialog(theme Theme) *RenameDialog {
	rd := &RenameDialog{
		theme:  theme,
		submit: true,
	}
	rd.form = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Value(&rd.name).
				CharLimit(50).
				Key("name"),
			huh.NewConfirm().
				Affirmative("Rename").
				Negative("Cancel").
				Value(&rd.submit).
				Key("confirm"),
		),
	).WithShowHelp(false)
	rd.form.SubmitCmd = nil
	rd.form.CancelCmd = nil
	return rd
}

// Init initializes the rename form.
func (rd *RenameDialog) Init() tea.Cmd {
	return rd.form.Init()
}

// ID implements Dialog.
func (rd *RenameDialog) ID() string {
	return RenameDialogID
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (rd *RenameDialog) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return ActionClose{}, nil
		}
	}

	m, cmd := rd.form.Update(msg)
	if f, ok := m.(*huh.Form); ok {
		rd.form = f
	}

	if rd.form.State == huh.StateCompleted {
		name := strings.TrimSpace(rd.name)
		if rd.submit && name != "" {
			return ActionSetDisplayName{Name: name}, cmd
		}
		return ActionClose{}, cmd
	}

	if rd.form.State == huh.StateAborted {
		return ActionClose{}, cmd
	}

	return nil, cmd
}

// Update forwards non-key messages to the huh form for internal state management.
func (rd *RenameDialog) Update(msg tea.Msg) (*RenameDialog, tea.Cmd) {
	m, cmd := rd.form.Update(msg)
	if f, ok := m.(*huh.Form); ok {
		rd.form = f
	}
	return rd, cmd
}

// Render implements Dialog.
func (rd *RenameDialog) Render(width, height int) string {
	rd.width = width
	rd.height = height
	return rd.view()
}

// view renders the RenameDialog content.
func (rd *RenameDialog) view() string {
	boxWidth := rd.theme.clampDialogWidth(DialogContentWidthWide, rd.width)
	title := lipgloss.NewStyle().Bold(true).Render("Rename")
	content := title + "\n\n" + rd.form.View()
	return rd.theme.boxStyle(boxWidth).Render(content)
}
