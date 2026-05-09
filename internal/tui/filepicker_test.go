package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestFilePicker_New(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	if fp.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", fp.peerName)
	}
	if fp.peerID != "p1" {
		t.Errorf("expected p1, got %s", fp.peerID)
	}
	if fp.selected == nil {
		t.Error("expected selected map to be initialized")
	}
}

func TestFilePicker_SelectedPaths(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	// Empty by default.
	if got := fp.SelectedPaths(); len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}

	// Add selections - should come back sorted.
	fp.selected["/z/beta.txt"] = true
	fp.selected["/a/alpha.txt"] = true

	got := fp.SelectedPaths()
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
	if got[0] != "/a/alpha.txt" || got[1] != "/z/beta.txt" {
		t.Errorf("expected sorted paths, got %v", got)
	}
}

func TestFilePicker_SelectionTracking(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	// Add a file path to selection.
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

func TestFilePicker_EscCancel(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	action, _ := fp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose on esc, got %T", action)
	}
}

func TestFilePicker_SendWithSelection(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	// 's' with no selection should not return an action.
	action, _ := fp.HandleMsg(tea.KeyPressMsg{Code: 's'})
	if action != nil {
		t.Error("expected no action with empty selection")
	}

	// 's' with selection should return ActionFileSelected.
	fp.selected["/tmp/a.txt"] = true
	fp.selected["/tmp/b.txt"] = true
	action, _ = fp.HandleMsg(tea.KeyPressMsg{Code: 's'})
	selected, ok := action.(ActionFileSelected)
	if !ok {
		t.Fatalf("expected ActionFileSelected, got %T", action)
	}
	if len(selected.Paths) != 2 {
		t.Errorf("expected 2 paths, got %d", len(selected.Paths))
	}
}

func TestFilePicker_SendNoSelection(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	fp.selected["/tmp/a.txt"] = true

	// 's' should return ActionFileSelected.
	action, _ := fp.HandleMsg(tea.KeyPressMsg{Code: 's'})
	if _, ok := action.(ActionFileSelected); !ok {
		t.Errorf("expected ActionFileSelected, got %T", action)
	}
}

func TestFilePicker_SpaceToggle(t *testing.T) {
	// Create a temp dir with a real file so the filepicker can list it.
	tmpDir := t.TempDir()
	f, err := os.Create(filepath.Join(tmpDir, "test.txt"))
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	fp.picker.CurrentDirectory = tmpDir

	// Initialize the picker to load directory contents.
	cmd := fp.Init()
	if cmd != nil {
		msg := cmd()
		fp.picker, _ = fp.picker.Update(msg)
	}

	// Space should toggle the highlighted file.
	highlighted := fp.picker.HighlightedPath()
	if highlighted == "" {
		t.Skip("no highlighted path available (empty dir listing)")
	}

	fp.HandleMsg(tea.KeyPressMsg{Code: tea.KeySpace})
	if !fp.selected[highlighted] {
		t.Error("expected file to be selected after space")
	}

	// Toggle again to deselect.
	fp.HandleMsg(tea.KeyPressMsg{Code: tea.KeySpace})
	if fp.selected[highlighted] {
		t.Error("expected file to be deselected after second space")
	}
}

func TestFilePicker_Render(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	view := fp.Render(80, 24)
	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
}

func TestFilePicker_RenderSelectedCount(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	// No "Selected" line when nothing is selected.
	view := fp.Render(80, 24)
	if strings.Contains(view, "Selected") {
		t.Error("should not show Selected line with no selection")
	}

	// Add selection.
	fp.selected["/tmp/hello.txt"] = true
	view = fp.Render(80, 24)
	if !strings.Contains(view, "Selected: 1 file") {
		t.Error("should show selected count")
	}

	// Plural.
	fp.selected["/tmp/world.txt"] = true
	view = fp.Render(80, 24)
	if !strings.Contains(view, "Selected: 2 files") {
		t.Error("should show plural selected count")
	}
}

func TestFilePicker_WindowSize(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")

	fp, _ = fp.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	if fp.width != 100 {
		t.Errorf("expected width 100, got %d", fp.width)
	}
	if fp.height != 40 {
		t.Errorf("expected height 40, got %d", fp.height)
	}
}

func TestFilePicker_Init(t *testing.T) {
	fp := NewFilePicker(DefaultTheme(), "p1", "Alice")
	cmd := fp.Init()
	if cmd == nil {
		t.Error("expected Init to return a command for directory reading")
	}
}
