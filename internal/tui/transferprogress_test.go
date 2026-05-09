package tui

import (
	"strings"
	"testing"
)

func TestTransferProgress_New(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	if tp.status != StatusInProgress {
		t.Errorf("expected StatusInProgress, got %d", tp.status)
	}
	if tp.overallTotal != 1 {
		t.Errorf("expected overallTotal 1, got %d", tp.overallTotal)
	}
}

func TestTransferProgress_SetDirection(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetDirection(true)
	if !tp.sending {
		t.Error("expected sending=true")
	}
	tp.SetDirection(false)
	if tp.sending {
		t.Error("expected sending=false")
	}
}

func TestTransferProgress_SetPeerName(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetPeerName("Alice")
	if tp.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", tp.peerName)
	}
}

func TestTransferProgress_UpdateProgress(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.UpdateProgress(1, "b.zip", 5000, 9000, 2000, 3000)
	if tp.fileIdx != 1 {
		t.Errorf("expected fileIdx 1, got %d", tp.fileIdx)
	}
	if tp.fileName != "b.zip" {
		t.Errorf("expected fileName b.zip, got %s", tp.fileName)
	}
	if tp.bytesTransferred != 5000 {
		t.Errorf("expected bytesTransferred 5000, got %d", tp.bytesTransferred)
	}
	if tp.totalBytes != 9000 {
		t.Errorf("expected totalBytes 9000, got %d", tp.totalBytes)
	}
	if tp.fileBytesDone != 2000 {
		t.Errorf("expected fileBytesDone 2000, got %d", tp.fileBytesDone)
	}
	if tp.fileTotalSize != 3000 {
		t.Errorf("expected fileTotalSize 3000, got %d", tp.fileTotalSize)
	}
}

func TestTransferProgress_SetOverallProgress(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetOverallProgress(3, 5)
	if tp.overallCurrent != 3 {
		t.Errorf("expected overallCurrent 3, got %d", tp.overallCurrent)
	}
	if tp.overallTotal != 5 {
		t.Errorf("expected overallTotal 5, got %d", tp.overallTotal)
	}
}

func TestTransferProgress_SetComplete(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.UpdateProgress(0, "a.zip", 500, 1000, 500, 1000)
	tp.SetComplete()

	if tp.status != StatusComplete {
		t.Error("expected StatusComplete")
	}
	if tp.bytesTransferred != tp.totalBytes {
		t.Errorf("expected bytesTransferred == totalBytes, got %d != %d", tp.bytesTransferred, tp.totalBytes)
	}
}

func TestTransferProgress_SetFailed(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetFailed("connection lost")

	if tp.status != StatusFailed {
		t.Error("expected StatusFailed")
	}
	if tp.errMsg != "connection lost" {
		t.Errorf("expected error msg, got %q", tp.errMsg)
	}
}

func TestTransferProgress_Render_Sending(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetDirection(true)
	tp.SetPeerName("Alice")
	tp.UpdateProgress(0, "test.zip", 512*1024, 1024*1024, 512*1024, 1024*1024)

	view := tp.Render(80)
	if !strings.Contains(view, "Sending to") {
		t.Error("view should contain 'Sending to'")
	}
	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "test.zip") {
		t.Error("view should contain file name")
	}
	if !strings.Contains(view, "50%") {
		t.Error("view should contain percentage")
	}
}

func TestTransferProgress_Render_Receiving(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetDirection(false)
	tp.SetPeerName("Bob")
	tp.UpdateProgress(0, "photo.jpg", 100, 1000, 100, 1000)

	view := tp.Render(80)
	if !strings.Contains(view, "Receiving from") {
		t.Error("view should contain 'Receiving from'")
	}
	if !strings.Contains(view, "Bob") {
		t.Error("view should contain peer name")
	}
}

func TestTransferProgress_Render_MultiFile(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetDirection(true)
	tp.SetPeerName("Bob")
	tp.UpdateProgress(1, "b.zip", 5000, 9000, 2000, 3000)
	tp.SetOverallProgress(2, 5)

	view := tp.Render(80)
	if !strings.Contains(view, "2 of 5") {
		t.Error("multi-file view should contain file index")
	}
	if !strings.Contains(view, "Overall") {
		t.Error("multi-file view should contain Overall progress")
	}
	if !strings.Contains(view, "2/5 files") {
		t.Error("multi-file view should show file count")
	}
}

func TestTransferProgress_Render_SingleFile(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetDirection(true)
	tp.SetPeerName("Alice")
	tp.SetOverallProgress(1, 1)
	tp.UpdateProgress(0, "single.txt", 500, 1000, 500, 1000)

	view := tp.Render(80)
	// Single file should not show "Overall" or "of 1"
	if strings.Contains(view, "Overall") {
		t.Error("single-file view should not contain Overall")
	}
}

func TestTransferProgress_Render_Complete(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetDirection(true)
	tp.SetPeerName("Alice")
	tp.UpdateProgress(0, "a.zip", 1000, 1000, 1000, 1000)
	tp.SetComplete()

	view := tp.Render(80)
	if !strings.Contains(view, "Transfer complete") {
		t.Error("completed view should show completion message")
	}
}

func TestTransferProgress_Render_Failed(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	tp.SetDirection(false)
	tp.SetPeerName("Alice")
	tp.UpdateProgress(0, "a.zip", 500, 1000, 500, 1000)
	tp.SetFailed("timeout")

	view := tp.Render(80)
	if !strings.Contains(view, "timeout") {
		t.Error("failed view should show error message")
	}
}

func TestTransferProgress_FilePercent(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		total    int64
		expected float64
	}{
		{"zero total", 0, 0, 0},
		{"half", 500, 1000, 0.5},
		{"full", 1000, 1000, 1.0},
		{"overflow clamped", 1500, 1000, 1.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tp := NewTransferProgress(DefaultTheme())
			tp.fileBytesDone = tt.bytes
			tp.fileTotalSize = tt.total
			got := tp.filePercent()
			if got != tt.expected {
				t.Errorf("filePercent() = %f, want %f", got, tt.expected)
			}
		})
	}
}

func TestTransferProgress_OverallPercent(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		total    int64
		expected float64
	}{
		{"zero total", 0, 0, 0},
		{"half", 500, 1000, 0.5},
		{"full", 1000, 1000, 1.0},
		{"overflow clamped", 1500, 1000, 1.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tp := NewTransferProgress(DefaultTheme())
			tp.bytesTransferred = tt.bytes
			tp.totalBytes = tt.total
			got := tp.overallPercent()
			if got != tt.expected {
				t.Errorf("overallPercent() = %f, want %f", got, tt.expected)
			}
		})
	}
}

func TestTransferProgress_SpeedString(t *testing.T) {
	tp := NewTransferProgress(DefaultTheme())
	// No speed data yet.
	if s := tp.speedString(); s != "" {
		t.Errorf("expected empty speed string, got %q", s)
	}

	// Simulate speed.
	tp.currentSpeed = 1024 * 1024 // 1MB/s
	s := tp.speedString()
	if !strings.Contains(s, "MB/s") {
		t.Errorf("expected MB/s in speed string, got %q", s)
	}
}
