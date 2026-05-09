package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// TransferRequestDialogID is the unique identifier for TransferRequest dialogs.
const TransferRequestDialogID = "transfer-request"

// TransferRequest is a dialog to accept/reject an incoming file transfer.
// It uses huh.Form with huh.Confirm for the accept/reject interaction.
type TransferRequest struct {
	theme     Theme
	peerName  string
	files     []FileInfo
	totalSize int64
	width     int
	height    int

	form    *huh.Form
	initCmd tea.Cmd

	accepted bool
}

// NewTransferRequest creates a new TransferRequest dialog.
func NewTransferRequest(theme Theme, peerName string, files []FileInfo, totalSize int64) *TransferRequest {
	tr := &TransferRequest{
		theme:     theme,
		peerName:  peerName,
		files:     files,
		totalSize: totalSize,
		accepted:  true, // Default to accept button focused.
	}
	tr.form = huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Incoming transfer from %s", peerName)).
				Description(formatFileList(files, totalSize)).
				Affirmative("Accept").
				Negative("Reject").
				Value(&tr.accepted),
		),
	).WithShowHelp(false)
	// Init the form to focus the first field (required for rendering).
	// The returned command handles window size requests and is returned
	// separately via Init() for the app to process.
	tr.initCmd = tr.form.Init()
	return tr
}

// formatFileList builds the description string for the confirm dialog.
func formatFileList(files []FileInfo, totalSize int64) string {
	var sb strings.Builder
	maxFiles := 5
	for i, f := range files {
		if i >= maxFiles {
			sb.WriteString(fmt.Sprintf("  ... and %d more\n", len(files)-maxFiles))
			break
		}
		sb.WriteString(fmt.Sprintf("  %s  %s\n", truncate(f.Name, 28), sizeSuffix(f.Size)))
	}
	totalLine := fmt.Sprintf("Total: %d file", len(files))
	if len(files) != 1 {
		totalLine += "s"
	}
	totalLine += ", " + sizeSuffix(totalSize)
	sb.WriteString(totalLine)
	return sb.String()
}

// Init returns the form's init command for the app to process.
func (tr *TransferRequest) Init() tea.Cmd {
	return tr.initCmd
}

// ID implements Dialog.
func (tr *TransferRequest) ID() string {
	return TransferRequestDialogID
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (tr *TransferRequest) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tr.width = msg.Width
		tr.height = msg.Height
		return nil, nil
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return ActionRejectTransfer{}, nil
		}
	}

	model, cmd := tr.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		tr.form = f
	}

	// Drain any internal huh commands (e.g. nextFieldMsg).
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
		if tr.accepted {
			return ActionAcceptTransfer{}, nil
		}
		return ActionRejectTransfer{}, nil
	}
	if tr.form.State == huh.StateAborted {
		return ActionRejectTransfer{}, nil
	}

	return nil, nil
}

// Update forwards non-key messages to the huh form for internal state management.
func (tr *TransferRequest) Update(msg tea.Msg) (*TransferRequest, tea.Cmd) {
	model, cmd := tr.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		tr.form = f
	}
	return tr, cmd
}

// HandleMouseClick handles a mouse click at component-relative coordinates.
// Returns an Action if the click was consumed, nil otherwise.
func (tr *TransferRequest) HandleMouseClick(x, y int) Action {
	hit := DialogButtonHitTest(tr.view(), 2, DialogContentWidth-2, x, y, boxContentOffset, 1)
	switch hit {
	case 0:
		return ActionAcceptTransfer{}
	case 1:
		return ActionRejectTransfer{}
	}
	return nil
}

// Render implements Dialog.
func (tr *TransferRequest) Render(width, height int) string {
	tr.width = width
	tr.height = height
	return tr.view()
}

// view renders the TransferRequest dialog content.
func (tr *TransferRequest) view() string {
	return tr.theme.boxStyle(DialogContentWidth).Render(tr.form.View())
}
