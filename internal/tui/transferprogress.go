package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/lipgloss/v2"
)

// TransferProgress displays file transfer progress using bubbles/v2/progress
// for the animated gradient bar. This is an imperative component — no
// standalone tea.Model. The main App calls its methods directly.
type TransferProgress struct {
	progress        progress.Model
	overallProgress progress.Model
	theme           Theme

	// Transfer metadata.
	sending  bool
	peerName string

	// Current file state.
	fileIdx       int
	fileName      string
	fileBytesDone int64
	fileTotalSize int64

	// Overall transfer progress.
	bytesTransferred int64
	totalBytes       int64

	// Multi-file overall progress.
	overallCurrent int
	overallTotal   int

	// Speed calculation.
	startTime      time.Time
	lastSpeedTime  time.Time
	lastSpeedBytes int64
	currentSpeed   float64 // bytes per second, smoothed

	// Status.
	status TransferStatus
	errMsg string
}

// NewTransferProgress creates a new TransferProgress component.
func NewTransferProgress(theme Theme) *TransferProgress {
	bar := progress.New(
		progress.WithColors(theme.Primary, theme.Success),
		progress.WithoutPercentage(),
	)
	overallBar := progress.New(
		progress.WithColors(theme.Dim, theme.Primary),
		progress.WithoutPercentage(),
	)
	return &TransferProgress{
		progress:        bar,
		overallProgress: overallBar,
		theme:           theme,
		startTime:       time.Now(),
		lastSpeedTime:   time.Now(),
		status:          StatusInProgress,
		overallTotal:    1,
	}
}

// SetDirection sets whether we are sending or receiving.
func (t *TransferProgress) SetDirection(sending bool) {
	t.sending = sending
}

// SetPeerName sets the remote peer's display name.
func (t *TransferProgress) SetPeerName(name string) {
	t.peerName = name
}

// UpdateProgress updates the current file transfer state.
func (t *TransferProgress) UpdateProgress(fileIdx int, fileName string, bytesTransferred, totalBytes, fileBytesDone, fileTotalSize int64) {
	t.fileIdx = fileIdx
	t.fileName = fileName
	t.bytesTransferred = bytesTransferred
	t.totalBytes = totalBytes
	t.fileBytesDone = fileBytesDone
	t.fileTotalSize = fileTotalSize
	t.updateSpeed()
}

// SetOverallProgress sets multi-file progress counters.
func (t *TransferProgress) SetOverallProgress(current, total int) {
	t.overallCurrent = current
	t.overallTotal = total
}

// SetComplete marks the transfer as complete.
func (t *TransferProgress) SetComplete() {
	t.status = StatusComplete
	t.bytesTransferred = t.totalBytes
}

// SetFailed marks the transfer as failed with an error message.
func (t *TransferProgress) SetFailed(err string) {
	t.status = StatusFailed
	t.errMsg = err
}

// Render renders the transfer progress view at the given width.
func (t *TransferProgress) Render(width int) string {
	boxWidth := t.theme.clampDialogWidth(DialogContentWidth, width)
	contentWidth := t.theme.boxContentWidth(boxWidth)
	t.progress.SetWidth(contentWidth)
	t.overallProgress.SetWidth(contentWidth)

	var sb strings.Builder

	// Direction + peer name header.
	dirWord := "Sending to"
	if !t.sending {
		dirWord = "Receiving from"
	}
	title := fmt.Sprintf("%s %s", dirWord, truncate(t.peerName, 25))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")

	// Current file name + index.
	displayName := t.fileName
	if displayName == "" {
		displayName = "..."
	}
	if t.overallTotal > 1 {
		sb.WriteString(fmt.Sprintf("%s (%d of %d)\n", truncate(displayName, contentWidth-12), t.fileIdx+1, t.overallTotal))
	} else {
		sb.WriteString(truncate(displayName, contentWidth) + "\n")
	}

	// Per-file progress bar with percentage.
	pct := t.filePercent()
	sb.WriteString(t.progress.ViewAs(pct) + fmt.Sprintf(" %d%%\n", int(pct*100)))

	// Bytes transferred / total + speed (per-file).
	sizeLine := fmt.Sprintf("%s / %s", sizeSuffix(t.fileBytesDone), sizeSuffix(t.fileTotalSize))
	if speedStr := t.speedString(); speedStr != "" {
		sizeLine += "  " + speedStr
	}
	sb.WriteString(sizeLine + "\n")

	// Overall progress for multi-file transfers.
	if t.overallTotal > 1 {
		overallPct := t.overallPercent()
		sb.WriteString(fmt.Sprintf("\nOverall: %d/%d files  %d%%\n", t.overallCurrent, t.overallTotal, int(overallPct*100)))
		sb.WriteString(t.overallProgress.ViewAs(overallPct) + "\n")
	}

	// Status messages.
	switch t.status {
	case StatusComplete:
		sb.WriteString("\n" + lipgloss.NewStyle().Foreground(t.theme.Success).Render("✓ Transfer complete!"))
	case StatusFailed:
		sb.WriteString("\n" + t.theme.ErrorStyle.Render(fmt.Sprintf("✗ %s", t.errMsg)))
	}

	return t.theme.boxStyle(boxWidth).Render(sb.String())
}

// filePercent returns the current file progress as 0.0-1.0.
func (t *TransferProgress) filePercent() float64 {
	if t.fileTotalSize <= 0 {
		return 0
	}
	pct := float64(t.fileBytesDone) / float64(t.fileTotalSize)
	if pct > 1 {
		pct = 1
	}
	return pct
}

// overallPercent returns the overall multi-file progress as 0.0-1.0.
func (t *TransferProgress) overallPercent() float64 {
	if t.totalBytes <= 0 {
		return 0
	}
	pct := float64(t.bytesTransferred) / float64(t.totalBytes)
	if pct > 1 {
		pct = 1
	}
	return pct
}

// updateSpeed recalculates transfer speed using an exponential moving average
// sampled every 500ms to avoid jitter.
func (t *TransferProgress) updateSpeed() {
	now := time.Now()
	elapsed := now.Sub(t.lastSpeedTime).Seconds()
	if elapsed < 0.5 {
		return
	}

	bytesDelta := t.bytesTransferred - t.lastSpeedBytes
	if bytesDelta < 0 {
		bytesDelta = 0
	}
	instantSpeed := float64(bytesDelta) / elapsed

	// Exponential moving average (α=0.3 for smoothing).
	if t.currentSpeed == 0 {
		t.currentSpeed = instantSpeed
	} else {
		t.currentSpeed = 0.3*instantSpeed + 0.7*t.currentSpeed
	}

	t.lastSpeedTime = now
	t.lastSpeedBytes = t.bytesTransferred
}

// speedString returns a formatted speed string like "1.5MB/s", or "" if
// not enough data has been collected.
func (t *TransferProgress) speedString() string {
	if t.currentSpeed < 1 {
		return ""
	}
	return sizeSuffix(int64(t.currentSpeed)) + "/s"
}
