package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTransferRequest_New(t *testing.T) {
	files := []FileInfo{
		{Name: "photo.jpg", MIME: "image/jpeg", Size: 2400000},
		{Name: "doc.pdf", MIME: "application/pdf", Size: 160000},
	}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 2560000)
	if tr.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", tr.peerName)
	}
	if len(tr.files) != 2 {
		t.Errorf("expected 2 files, got %d", len(tr.files))
	}
	if tr.form == nil {
		t.Error("expected form to be initialized")
	}
	if !tr.accepted {
		t.Error("expected accepted to default to true")
	}
}

func TestTransferRequest_EscRejects(t *testing.T) {
	tr := NewTransferRequest(DefaultTheme(), "Alice", nil, 0)

	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionRejectTransfer); !ok {
		t.Errorf("expected ActionRejectTransfer on esc, got %T", action)
	}
}

func TestTransferRequest_AcceptViaY(t *testing.T) {
	files := []FileInfo{{Name: "test.txt", Size: 100}}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 100)

	// Press 'y' to accept — huh Confirm handles this key directly.
	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: -1, Text: "y"})
	if _, ok := action.(ActionAcceptTransfer); !ok {
		t.Errorf("expected ActionAcceptTransfer after pressing y, got %T", action)
	}
}

func TestTransferRequest_RejectViaN(t *testing.T) {
	files := []FileInfo{{Name: "test.txt", Size: 100}}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 100)

	// Press 'n' to reject.
	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: -1, Text: "n"})
	if _, ok := action.(ActionRejectTransfer); !ok {
		t.Errorf("expected ActionRejectTransfer after pressing n, got %T", action)
	}
}

func TestTransferRequest_AcceptViaEnter(t *testing.T) {
	files := []FileInfo{{Name: "test.txt", Size: 100}}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 100)

	// Default value is true (accept), so pressing enter submits as accept.
	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionAcceptTransfer); !ok {
		t.Errorf("expected ActionAcceptTransfer when form completes with accept, got %T", action)
	}
}

func TestTransferRequest_RejectViaToggleAndEnter(t *testing.T) {
	files := []FileInfo{{Name: "test.txt", Size: 100}}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 100)

	// Toggle to reject (left/right/h/l toggles in huh confirm).
	tr.HandleMsg(tea.KeyPressMsg{Code: -1, Text: "l"})

	// Submit with enter.
	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionRejectTransfer); !ok {
		t.Errorf("expected ActionRejectTransfer after toggling to reject and pressing enter, got %T", action)
	}
}

func TestTransferRequest_Render(t *testing.T) {
	files := []FileInfo{
		{Name: "photo.jpg", MIME: "image/jpeg", Size: 2400000},
	}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 2400000)

	view := tr.Render(80, 24)
	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "photo.jpg") {
		t.Error("view should contain file name")
	}
	if !strings.Contains(view, "Accept") {
		t.Error("view should contain Accept button")
	}
	if !strings.Contains(view, "Reject") {
		t.Error("view should contain Reject button")
	}
}

func TestTransferRequest_RenderManyFiles(t *testing.T) {
	files := []FileInfo{
		{Name: "a.txt", Size: 100},
		{Name: "b.txt", Size: 200},
		{Name: "c.txt", Size: 300},
		{Name: "d.txt", Size: 400},
		{Name: "e.txt", Size: 500},
		{Name: "f.txt", Size: 600},
		{Name: "g.txt", Size: 700},
	}
	tr := NewTransferRequest(DefaultTheme(), "Bob", files, 2800)
	view := tr.Render(80, 24)

	if !strings.Contains(view, "... and 2 more") {
		t.Error("view should show overflow count for >5 files")
	}
	if !strings.Contains(view, "7 files") {
		t.Error("view should show total file count")
	}
}

func TestTransferRequest_WindowSize(t *testing.T) {
	tr := NewTransferRequest(DefaultTheme(), "Alice", nil, 0)
	action, _ := tr.HandleMsg(tea.WindowSizeMsg{Width: 100, Height: 50})
	if action != nil {
		t.Errorf("expected nil action for window size, got %T", action)
	}
	if tr.width != 100 {
		t.Errorf("expected width 100, got %d", tr.width)
	}
	if tr.height != 50 {
		t.Errorf("expected height 50, got %d", tr.height)
	}
}

func TestFormatFileList(t *testing.T) {
	tests := []struct {
		name      string
		files     []FileInfo
		totalSize int64
		contains  []string
	}{
		{
			name:      "single file",
			files:     []FileInfo{{Name: "test.txt", Size: 1024}},
			totalSize: 1024,
			contains:  []string{"test.txt", "1.0KB", "1 file"},
		},
		{
			name: "multiple files",
			files: []FileInfo{
				{Name: "a.txt", Size: 100},
				{Name: "b.txt", Size: 200},
			},
			totalSize: 300,
			contains:  []string{"a.txt", "b.txt", "2 files"},
		},
		{
			name: "overflow",
			files: []FileInfo{
				{Name: "1.txt", Size: 10},
				{Name: "2.txt", Size: 10},
				{Name: "3.txt", Size: 10},
				{Name: "4.txt", Size: 10},
				{Name: "5.txt", Size: 10},
				{Name: "6.txt", Size: 10},
			},
			totalSize: 60,
			contains:  []string{"... and 1 more", "6 files"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatFileList(tt.files, tt.totalSize)
			for _, s := range tt.contains {
				if !strings.Contains(result, s) {
					t.Errorf("expected %q to contain %q", result, s)
				}
			}
		})
	}
}
