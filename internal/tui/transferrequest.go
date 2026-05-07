package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// TransferRequest is a dialog to accept/reject an incoming file transfer.
type TransferRequest struct {
	theme     Theme
	peerName  string
	files     []FileInfo
	totalSize int64
	focusBtn  int // 0=accept, 1=reject
	width     int
	height    int

	OnAccept func()
	OnReject func()
}

// NewTransferRequest creates a new TransferRequest dialog.
func NewTransferRequest(theme Theme, peerName string, files []FileInfo, totalSize int64) *TransferRequest {
	return &TransferRequest{
		theme:     theme,
		peerName:  peerName,
		files:     files,
		totalSize: totalSize,
	}
}

// Update handles messages for the TransferRequest dialog.
func (tr *TransferRequest) Update(msg tea.Msg) (*TransferRequest, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tr.width = msg.Width
		tr.height = msg.Height
		return tr, nil
	case tea.KeyPressMsg:
		return tr.handleKey(msg)
	}
	return tr, nil
}

func (tr *TransferRequest) handleKey(msg tea.KeyPressMsg) (*TransferRequest, tea.Cmd) {
	switch msg.String() {
	case "tab":
		tr.focusBtn = (tr.focusBtn + 1) % 2
	case "shift+tab":
		tr.focusBtn = (tr.focusBtn + 1) % 2
	case "enter":
		if tr.focusBtn == 0 && tr.OnAccept != nil {
			tr.OnAccept()
		} else if tr.focusBtn == 1 && tr.OnReject != nil {
			tr.OnReject()
		}
	case "esc":
		if tr.OnReject != nil {
			tr.OnReject()
		}
	}
	return tr, nil
}

// View renders the TransferRequest dialog.
func (tr *TransferRequest) View() string {
	const contentWidth = 44

	var sb strings.Builder

	title := lipgloss.NewStyle().Bold(true).Render("Incoming File Transfer")
	sb.WriteString(title + "\n\n")

	sb.WriteString(fmt.Sprintf("From: %s\n", truncate(tr.peerName, contentWidth-8)))
	sb.WriteString("\n")

	sb.WriteString("Files:\n")
	maxFiles := 5
	for i, f := range tr.files {
		if i >= maxFiles {
			sb.WriteString(fmt.Sprintf("  ... and %d more\n", len(tr.files)-maxFiles))
			break
		}
		sb.WriteString(fmt.Sprintf("  %s  %s\n", truncate(f.Name, contentWidth-16), sizeSuffix(f.Size)))
	}

	sb.WriteString("\n")
	totalLine := fmt.Sprintf("Total: %d file", len(tr.files))
	if len(tr.files) != 1 {
		totalLine += "s"
	}
	totalLine += ", " + sizeSuffix(tr.totalSize)
	sb.WriteString(totalLine + "\n\n")

	// Buttons
	acceptBtn := Button{Label: "ACCEPT", Active: tr.focusBtn == 0}
	rejectBtn := Button{Label: "REJECT", Active: tr.focusBtn == 1}
	sb.WriteString(Buttons([]Button{acceptBtn, rejectBtn}, tr.theme.Buttons, contentWidth-2))

	return tr.theme.boxStyle(contentWidth).Render(sb.String())
}
