package tui

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestFilePicker_New(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	if fp.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", fp.peerName)
	}
	if fp.currentDir == "" {
		t.Error("expected currentDir to be set")
	}
}

func TestFilePicker_Navigate(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	// Navigate to temp dir
	tmpDir := os.TempDir()
	fp.navigate(tmpDir)

	if fp.currentDir != tmpDir {
		t.Errorf("expected %s, got %s", tmpDir, fp.currentDir)
	}
	if fp.cursor != 0 {
		t.Errorf("expected cursor 0, got %d", fp.cursor)
	}
}

func TestFilePicker_NavigateInvalid(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	fp.navigate("/nonexistent/path/xyz")
	if fp.errMsg == "" {
		t.Error("expected error message for invalid path")
	}
}

func TestFilePicker_UpDown(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	// Navigate to a directory we know has entries
	fp.navigate(os.TempDir())

	if len(fp.entries) > 0 {
		fp, _ = fp.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
		if len(fp.entries) > 1 {
			if fp.cursor != 1 {
				t.Errorf("expected cursor 1, got %d", fp.cursor)
			}
		}

		fp, _ = fp.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})
		if fp.cursor != 0 {
			t.Errorf("expected cursor 0, got %d", fp.cursor)
		}
	}
}

func TestFilePicker_EscCancel(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	canceled := false
	fp.OnCancel = func() { canceled = true }

	fp, _ = fp.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !canceled {
		t.Error("expected OnCancel on esc")
	}
}

func TestFilePicker_View(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	fp.width = 80
	fp.height = 24

	view := fp.View()
	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "..") {
		t.Error("view should contain parent dir entry")
	}
}

func TestFilePicker_SelectionTracking(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	// Add a fake file path to selection.
	fp.selected["/fake/test.txt"] = true
	if len(fp.selected) != 1 {
		t.Errorf("expected 1 selected, got %d", len(fp.selected))
	}

	// Deselect.
	delete(fp.selected, "/fake/test.txt")
	if len(fp.selected) != 0 {
		t.Errorf("expected 0 selected, got %d", len(fp.selected))
	}
}
