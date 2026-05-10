package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

const (
	tcActionClose = "close"
	tcActionOpen  = "open"
)

// TransferCompleteDialogID is the unique identifier for TransferComplete dialogs.
const TransferCompleteDialogID = "transfer-complete"

// TransferComplete shows the result after a transfer finishes.
// It uses a huh.Form with a Select field instead of custom button management.
type TransferComplete struct {
	theme     Theme
	form      *huh.Form
	choice    string
	direction TransferDirection
	saveDir   string
	width     int
	height    int
}

// NewTransferComplete creates a new TransferComplete dialog.
func NewTransferComplete(theme Theme, direction TransferDirection, peerName string, files []FileInfo, saveDir string) *TransferComplete {
	tc := &TransferComplete{
		theme:     theme,
		direction: direction,
		saveDir:   saveDir,
	}

	options := []huh.Option[string]{
		huh.NewOption("Close", tcActionClose),
	}
	if direction == DirRecv && saveDir != "" {
		options = append(options, huh.NewOption("Open Folder", tcActionOpen))
	}

	tc.form = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(formatTransferTitle(direction, peerName, files)).
				Description(formatTransferDescription(files, saveDir, direction)).
				Options(options...).
				Value(&tc.choice),
		),
	).WithShowHelp(false)

	return tc
}

// ID implements Dialog.
func (tc *TransferComplete) ID() string {
	return TransferCompleteDialogID
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (tc *TransferComplete) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tc.form.WithWidth(msg.Width)
		tc.form.WithHeight(msg.Height)
		return nil, nil
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return ActionClose{}, nil
		}
	}

	model, cmd := tc.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		tc.form = f
	}

	// The huh form may need multiple Update rounds to complete (e.g. Enter
	// triggers nextFieldMsg which must be processed). Drain internal commands
	// until the form settles or completes.
	for cmd != nil && tc.form.State != huh.StateCompleted {
		next := cmd()
		if next == nil {
			break
		}
		model, cmd = tc.form.Update(next)
		if f, ok := model.(*huh.Form); ok {
			tc.form = f
		}
	}

	if tc.form.State == huh.StateCompleted {
		return tc.resolveAction(), nil
	}

	return nil, nil
}

// Update forwards non-key messages to the huh form for internal state management.
func (tc *TransferComplete) Update(msg tea.Msg) (*TransferComplete, tea.Cmd) {
	model, cmd := tc.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		tc.form = f
	}
	return tc, cmd
}

// Render implements Dialog.
func (tc *TransferComplete) Render(width, height int) string {
	tc.width = width
	tc.height = height
	boxWidth := tc.theme.clampDialogWidth(DialogContentWidth, width)
	return tc.theme.boxStyle(boxWidth).Render(tc.view())
}

// view returns the raw form content without box styling.
func (tc *TransferComplete) view() string {
	return tc.form.View()
}

// resolveAction maps the selected choice to an Action type.
func (tc *TransferComplete) resolveAction() Action {
	switch tc.choice {
	case tcActionOpen:
		return ActionOpenDir{Path: tc.saveDir}
	default:
		return ActionClose{}
	}
}

// formatTransferTitle builds the title line for the dialog.
func formatTransferTitle(direction TransferDirection, peerName string, files []FileInfo) string {
	dirWord := "Sent"
	prep := "to"
	if direction == DirRecv {
		dirWord = "Received"
		prep = "from"
	}
	summary := fmt.Sprintf("%s %d file", dirWord, len(files))
	if len(files) != 1 {
		summary += "s"
	}
	summary += fmt.Sprintf(" %s %s", prep, truncate(peerName, 20))
	return summary
}

// formatTransferDescription builds the description with file list and save dir.
func formatTransferDescription(files []FileInfo, saveDir string, direction TransferDirection) string {
	var sb strings.Builder
	const maxFiles = 5
	for i, f := range files {
		if i >= maxFiles {
			sb.WriteString(fmt.Sprintf("  ... and %d more\n", len(files)-maxFiles))
			break
		}
		sb.WriteString(fmt.Sprintf("  %s  %s\n", truncate(f.Name, 28), sizeSuffix(f.Size)))
	}
	if saveDir != "" && direction == DirRecv {
		sb.WriteString(fmt.Sprintf("\nSaved to: %s", truncate(saveDir, 32)))
	}
	return sb.String()
}
