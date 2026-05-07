package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// TransferComplete shows the result after a transfer finishes.
type TransferComplete struct {
	theme     Theme
	direction TransferDirection
	peerName  string
	files     []FileInfo
	saveDir   string
	focusBtn  int // 0=close, 1=open folder
	width     int
	height    int

	OnClose   func()
	OnOpenDir func(path string)
}

// NewTransferComplete creates a new TransferComplete dialog.
func NewTransferComplete(theme Theme, direction TransferDirection, peerName string, files []FileInfo, saveDir string) *TransferComplete {
	return &TransferComplete{
		theme:     theme,
		direction: direction,
		peerName:  peerName,
		files:     files,
		saveDir:   saveDir,
	}
}

// Update handles messages for the TransferComplete dialog.
func (tc *TransferComplete) Update(msg tea.Msg) (*TransferComplete, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tc.width = msg.Width
		tc.height = msg.Height
		return tc, nil
	case tea.KeyPressMsg:
		return tc.handleKey(msg)
	}
	return tc, nil
}

func (tc *TransferComplete) handleKey(msg tea.KeyPressMsg) (*TransferComplete, tea.Cmd) {
	switch msg.String() {
	case "tab", "shift+tab":
		tc.focusBtn = (tc.focusBtn + 1) % 2
	case "enter":
		if tc.focusBtn == 0 && tc.OnClose != nil {
			tc.OnClose()
		} else if tc.focusBtn == 1 && tc.OnOpenDir != nil {
			tc.OnOpenDir(tc.saveDir)
		}
	case "esc":
		if tc.OnClose != nil {
			tc.OnClose()
		}
	}
	return tc, nil
}

// View renders the TransferComplete dialog.
func (tc *TransferComplete) View() string {
	const contentWidth = 44

	var sb strings.Builder

	title := lipgloss.NewStyle().Bold(true).Render("Transfer Complete")
	sb.WriteString(title + "\n\n")

	dirWord := "Sent"
	prep := "to"
	if tc.direction == DirRecv {
		dirWord = "Received"
		prep = "from"
	}
	summary := fmt.Sprintf("%s %d file", dirWord, len(tc.files))
	if len(tc.files) != 1 {
		summary += "s"
	}
	summary += fmt.Sprintf(" %s %s", prep, truncate(tc.peerName, 20))
	sb.WriteString(summary + "\n\n")

	maxFiles := 5
	for i, f := range tc.files {
		if i >= maxFiles {
			sb.WriteString(fmt.Sprintf("  ... and %d more\n", len(tc.files)-maxFiles))
			break
		}
		sb.WriteString(fmt.Sprintf("  %s  %s\n", truncate(f.Name, contentWidth-16), sizeSuffix(f.Size)))
	}

	if tc.saveDir != "" && tc.direction == DirRecv {
		sb.WriteString(fmt.Sprintf("\nSaved to: %s\n", truncate(tc.saveDir, contentWidth-12)))
	}

	sb.WriteString("\n")

	// Buttons
	closeBtn := Button{Label: "CLOSE", Active: tc.focusBtn == 0}
	var btns []Button
	if tc.direction == DirRecv && tc.saveDir != "" {
		openBtn := Button{Label: "OPEN FOLDER", Active: tc.focusBtn == 1}
		btns = []Button{closeBtn, openBtn}
	} else {
		btns = []Button{closeBtn}
	}
	sb.WriteString(Buttons(btns, tc.theme.Buttons, contentWidth-2))

	return tc.theme.boxStyle(contentWidth).Render(sb.String())
}
