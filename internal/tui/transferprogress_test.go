package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTransferProgress_New(t *testing.T) {
	files := []FileInfo{{Name: "test.zip", Size: 1024 * 1024}}
	tp := NewTransferProgress(DefaultTheme(), "Alice", DirSend, files, 1024*1024)
	if tp.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", tp.peerName)
	}
	if tp.direction != DirSend {
		t.Error("expected DirSend")
	}
	if tp.status != StatusInProgress {
		t.Errorf("expected StatusInProgress, got %d", tp.status)
	}
}

func TestTransferProgress_SetProgress(t *testing.T) {
	files := []FileInfo{{Name: "a.zip", Size: 1000}, {Name: "b.zip", Size: 2000}}
	tp := NewTransferProgress(DefaultTheme(), "Bob", DirRecv, files, 3000)

	tp.SetProgress(1, 0.5, 2000)
	if tp.fileIndex != 1 {
		t.Errorf("expected fileIndex 1, got %d", tp.fileIndex)
	}
	if tp.progress != 0.5 {
		t.Errorf("expected progress 0.5, got %f", tp.progress)
	}
}

func TestTransferProgress_SetComplete(t *testing.T) {
	files := []FileInfo{{Name: "a.zip", Size: 1000}}
	tp := NewTransferProgress(DefaultTheme(), "Alice", DirSend, files, 1000)
	tp.SetComplete()

	if tp.status != StatusComplete {
		t.Error("expected StatusComplete")
	}
	if tp.progress != 1.0 {
		t.Errorf("expected progress 1.0, got %f", tp.progress)
	}
}

func TestTransferProgress_SetFailed(t *testing.T) {
	files := []FileInfo{{Name: "a.zip", Size: 1000}}
	tp := NewTransferProgress(DefaultTheme(), "Alice", DirSend, files, 1000)
	tp.SetFailed("connection lost")

	if tp.status != StatusFailed {
		t.Error("expected StatusFailed")
	}
	if tp.errMsg != "connection lost" {
		t.Errorf("expected error msg, got %q", tp.errMsg)
	}
}

func TestTransferProgress_EscCancel(t *testing.T) {
	files := []FileInfo{{Name: "a.zip", Size: 1000}}
	tp := NewTransferProgress(DefaultTheme(), "Alice", DirSend, files, 1000)
	canceled := false
	tp.OnCancel = func() { canceled = true }

	tp, _ = tp.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !canceled {
		t.Error("expected OnCancel on esc")
	}
}

func TestTransferProgress_View(t *testing.T) {
	files := []FileInfo{{Name: "test.zip", Size: 1024 * 1024}}
	tp := NewTransferProgress(DefaultTheme(), "Alice", DirSend, files, 1024*1024)
	tp.SetProgress(0, 0.5, 512*1024)

	view := tp.View()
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

func TestTransferProgress_ViewMultiFile(t *testing.T) {
	files := []FileInfo{
		{Name: "a.zip", Size: 1000},
		{Name: "b.zip", Size: 2000},
	}
	tp := NewTransferProgress(DefaultTheme(), "Bob", DirRecv, files, 3000)
	tp.SetProgress(1, 0.5, 2000)

	view := tp.View()
	if !strings.Contains(view, "Overall") {
		t.Error("multi-file view should contain Overall progress")
	}
}
