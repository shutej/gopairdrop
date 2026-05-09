package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// initTC creates a TransferComplete and runs its form Init.
func initTC(direction TransferDirection, peerName string, files []FileInfo, saveDir string) *TransferComplete {
	tc := NewTransferComplete(DefaultTheme(), direction, peerName, files, saveDir)
	// Run form Init to set up internal state.
	tc.form.Init()
	return tc
}

func TestTransferComplete_New(t *testing.T) {
	tests := []struct {
		name      string
		direction TransferDirection
		peerName  string
		saveDir   string
	}{
		{"recv with save dir", DirRecv, "Alice", "/tmp/downloads"},
		{"send no save dir", DirSend, "Bob", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := []FileInfo{{Name: "test.zip", Size: 1024}}
			tc := NewTransferComplete(DefaultTheme(), tt.direction, tt.peerName, files, tt.saveDir)
			if tc.direction != tt.direction {
				t.Errorf("expected direction %v, got %v", tt.direction, tc.direction)
			}
			if tc.saveDir != tt.saveDir {
				t.Errorf("expected saveDir %q, got %q", tt.saveDir, tc.saveDir)
			}
		})
	}
}

func TestTransferComplete_EscReturnsCloseAction(t *testing.T) {
	tc := initTC(DirRecv, "Alice", []FileInfo{{Name: "test.zip", Size: 1024}}, "/tmp")

	action, _ := tc.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTransferComplete_EnterCloseReturnsCloseAction(t *testing.T) {
	// Default selection is "Close" (first option), so Enter should return ActionClose.
	tc := initTC(DirSend, "Bob", []FileInfo{{Name: "test.zip", Size: 1024}}, "")

	action, _ := tc.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTransferComplete_SelectOpenFolderReturnsOpenDirAction(t *testing.T) {
	tc := initTC(DirRecv, "Alice", []FileInfo{{Name: "test.zip", Size: 1024}}, "/tmp/downloads")

	// Navigate down to "Open Folder" option.
	tc.HandleMsg(tea.KeyPressMsg{Code: tea.KeyDown})

	// Press enter to select it.
	action, _ := tc.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	openDir, ok := action.(ActionOpenDir)
	if !ok {
		t.Fatalf("expected ActionOpenDir, got %T", action)
	}
	if openDir.Path != "/tmp/downloads" {
		t.Errorf("expected path /tmp/downloads, got %q", openDir.Path)
	}
}

func TestTransferComplete_SendHasNoOpenFolder(t *testing.T) {
	tc := initTC(DirSend, "Bob", []FileInfo{{Name: "test.zip", Size: 1024}}, "")
	view := tc.Render(80, 24)

	if strings.Contains(view, "Open Folder") {
		t.Error("send view should not contain 'Open Folder' option")
	}
}

func TestTransferComplete_Render(t *testing.T) {
	tests := []struct {
		name      string
		direction TransferDirection
		peerName  string
		files     []FileInfo
		saveDir   string
		wantIn    []string
		wantOut   []string
	}{
		{
			name:      "recv single file",
			direction: DirRecv,
			peerName:  "Alice",
			files:     []FileInfo{{Name: "photo.jpg", Size: 2048}},
			saveDir:   "/tmp",
			wantIn:    []string{"Received", "Alice", "photo.jpg", "Saved to:", "Close", "Open Folder"},
			wantOut:   nil,
		},
		{
			name:      "send multiple files",
			direction: DirSend,
			peerName:  "Bob",
			files:     []FileInfo{{Name: "a.txt", Size: 100}, {Name: "b.txt", Size: 200}},
			saveDir:   "",
			wantIn:    []string{"Sent", "Bob", "a.txt", "b.txt", "Close"},
			wantOut:   []string{"Open Folder", "Saved to:"},
		},
		{
			name:      "recv no save dir",
			direction: DirRecv,
			peerName:  "Carol",
			files:     []FileInfo{{Name: "doc.pdf", Size: 1024}},
			saveDir:   "",
			wantIn:    []string{"Received", "Carol", "Close"},
			wantOut:   []string{"Open Folder", "Saved to:"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tc := initTC(tt.direction, tt.peerName, tt.files, tt.saveDir)
			view := tc.Render(80, 24)

			for _, want := range tt.wantIn {
				if !strings.Contains(view, want) {
					t.Errorf("view should contain %q", want)
				}
			}
			for _, notWant := range tt.wantOut {
				if strings.Contains(view, notWant) {
					t.Errorf("view should not contain %q", notWant)
				}
			}
		})
	}
}

func TestFormatTransferTitle(t *testing.T) {
	tests := []struct {
		name      string
		direction TransferDirection
		peerName  string
		files     []FileInfo
		wantIn    []string
	}{
		{
			name:      "single file sent",
			direction: DirSend,
			peerName:  "Bob",
			files:     []FileInfo{{Name: "test.zip", Size: 1024}},
			wantIn:    []string{"Sent", "1 file", "to", "Bob"},
		},
		{
			name:      "multiple files received",
			direction: DirRecv,
			peerName:  "Alice",
			files:     []FileInfo{{Name: "a.txt", Size: 100}, {Name: "b.txt", Size: 200}},
			wantIn:    []string{"Received", "2 files", "from", "Alice"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title := formatTransferTitle(tt.direction, tt.peerName, tt.files)
			for _, want := range tt.wantIn {
				if !strings.Contains(title, want) {
					t.Errorf("title %q should contain %q", title, want)
				}
			}
		})
	}
}

func TestFormatTransferDescription(t *testing.T) {
	tests := []struct {
		name      string
		files     []FileInfo
		saveDir   string
		direction TransferDirection
		wantIn    []string
		wantOut   []string
	}{
		{
			name:      "files with save dir",
			files:     []FileInfo{{Name: "photo.jpg", Size: 2048}},
			saveDir:   "/tmp/downloads",
			direction: DirRecv,
			wantIn:    []string{"photo.jpg", "2.0KB", "Saved to: /tmp/downloads"},
		},
		{
			name:      "many files truncated",
			files:     makeFiles(7),
			saveDir:   "",
			direction: DirSend,
			wantIn:    []string{"file_0.txt", "file_4.txt", "... and 2 more"},
			wantOut:   []string{"file_5.txt", "Saved to:"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := formatTransferDescription(tt.files, tt.saveDir, tt.direction)
			for _, want := range tt.wantIn {
				if !strings.Contains(desc, want) {
					t.Errorf("description should contain %q, got:\n%s", want, desc)
				}
			}
			for _, notWant := range tt.wantOut {
				if strings.Contains(desc, notWant) {
					t.Errorf("description should not contain %q", notWant)
				}
			}
		})
	}
}

func makeFiles(n int) []FileInfo {
	files := make([]FileInfo, n)
	for i := range files {
		files[i] = FileInfo{Name: strings.Replace("file_N.txt", "N", string(rune('0'+i)), 1), Size: int64(100 * (i + 1))}
	}
	return files
}
