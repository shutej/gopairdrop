package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// TransferProgress displays file transfer progress.
type TransferProgress struct {
	theme     Theme
	peerName  string
	direction TransferDirection
	files     []FileInfo
	fileIndex int
	progress  float64 // 0.0-1.0 for current file
	bytesDone int64
	totalSize int64
	startTime time.Time
	status    TransferStatus
	errMsg    string
	width     int
	height    int

	OnCancel func()
}

// NewTransferProgress creates a new TransferProgress component.
func NewTransferProgress(theme Theme, peerName string, direction TransferDirection, files []FileInfo, totalSize int64) *TransferProgress {
	return &TransferProgress{
		theme:     theme,
		peerName:  peerName,
		direction: direction,
		files:     files,
		totalSize: totalSize,
		startTime: time.Now(),
		status:    StatusInProgress,
	}
}

// Update handles messages for TransferProgress.
func (tp *TransferProgress) Update(msg tea.Msg) (*TransferProgress, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tp.width = msg.Width
		tp.height = msg.Height
		return tp, nil
	case tea.KeyPressMsg:
		if msg.String() == "esc" && tp.OnCancel != nil {
			tp.OnCancel()
		}
		return tp, nil
	}
	return tp, nil
}

// SetProgress updates the progress state.
func (tp *TransferProgress) SetProgress(fileIndex int, progress float64, bytesDone int64) {
	tp.fileIndex = fileIndex
	tp.progress = progress
	tp.bytesDone = bytesDone
}

// SetComplete marks the transfer as complete.
func (tp *TransferProgress) SetComplete() {
	tp.status = StatusComplete
	tp.progress = 1.0
	tp.bytesDone = tp.totalSize
}

// SetFailed marks the transfer as failed.
func (tp *TransferProgress) SetFailed(err string) {
	tp.status = StatusFailed
	tp.errMsg = err
}

// View renders the TransferProgress component.
func (tp *TransferProgress) View() string {
	const contentWidth = 44

	dirWord := "Sending to"
	if tp.direction == DirRecv {
		dirWord = "Receiving from"
	}

	var sb strings.Builder

	title := fmt.Sprintf("%s %s", dirWord, truncate(tp.peerName, 25))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")

	// Current file
	fileName := ""
	if tp.fileIndex < len(tp.files) {
		fileName = tp.files[tp.fileIndex].Name
	}
	sb.WriteString(fmt.Sprintf("%s (%d of %d)\n", truncate(fileName, contentWidth-16), tp.fileIndex+1, len(tp.files)))

	// Progress bar
	bar := renderProgressBar(tp.progress)
	sb.WriteString(fmt.Sprintf("%s %d%%\n", bar, int(tp.progress*100)))

	// Size and speed
	elapsed := time.Since(tp.startTime).Seconds()
	var speedStr string
	if elapsed > 0.1 && tp.bytesDone > 0 {
		speed := float64(tp.bytesDone) / elapsed
		speedStr = sizeSuffix(int64(speed)) + "/s"
	}
	sizeLine := fmt.Sprintf("%s / %s", sizeSuffix(tp.bytesDone), sizeSuffix(tp.totalSize))
	if speedStr != "" {
		sizeLine += "  ~  " + speedStr
	}
	sb.WriteString(sizeLine + "\n")

	// Overall progress (for multi-file)
	if len(tp.files) > 1 {
		overallPct := float64(0)
		if tp.totalSize > 0 {
			overallPct = float64(tp.bytesDone) / float64(tp.totalSize)
		}
		sb.WriteString(fmt.Sprintf("\nOverall: %d%%\n", int(overallPct*100)))
		overallBar := renderProgressBar(overallPct)
		sb.WriteString(fmt.Sprintf("%s %s / %s\n", overallBar, sizeSuffix(tp.bytesDone), sizeSuffix(tp.totalSize)))
	}

	// Status
	switch tp.status {
	case StatusComplete:
		sb.WriteString("\n" + lipgloss.NewStyle().Foreground(tp.theme.Success).Render("✓ Transfer complete!"))
	case StatusFailed:
		sb.WriteString("\n" + tp.theme.ErrorStyle.Render(fmt.Sprintf("✗ %s", tp.errMsg)))
	}

	return tp.theme.boxStyle(contentWidth).Render(sb.String())
}
