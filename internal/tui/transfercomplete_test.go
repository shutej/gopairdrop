package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTransferComplete_New(t *testing.T) {
	files := []FileInfo{{Name: "test.zip", Size: 1024}}
	tc := NewTransferComplete(DefaultTheme(), DirRecv, "Alice", files, "/tmp/downloads")
	if tc.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", tc.peerName)
	}
	if tc.direction != DirRecv {
		t.Error("expected DirRecv")
	}
}

func TestTransferComplete_TabCycles(t *testing.T) {
	files := []FileInfo{{Name: "test.zip", Size: 1024}}
	tc := NewTransferComplete(DefaultTheme(), DirRecv, "Alice", files, "/tmp")

	tc, _ = tc.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tc.focusBtn != 1 {
		t.Errorf("expected focus 1, got %d", tc.focusBtn)
	}

	tc, _ = tc.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tc.focusBtn != 0 {
		t.Errorf("expected focus 0 (wrap), got %d", tc.focusBtn)
	}
}

func TestTransferComplete_Close(t *testing.T) {
	tc := NewTransferComplete(DefaultTheme(), DirSend, "Bob", nil, "")
	closed := false
	tc.OnClose = func() { closed = true }

	tc, _ = tc.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !closed {
		t.Error("expected OnClose to be called")
	}
}

func TestTransferComplete_OpenDir(t *testing.T) {
	files := []FileInfo{{Name: "test.zip", Size: 1024}}
	tc := NewTransferComplete(DefaultTheme(), DirRecv, "Alice", files, "/tmp")
	openedPath := ""
	tc.OnOpenDir = func(path string) { openedPath = path }
	tc.focusBtn = 1

	tc, _ = tc.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if openedPath != "/tmp" {
		t.Errorf("expected /tmp, got %q", openedPath)
	}
}

func TestTransferComplete_EscCloses(t *testing.T) {
	tc := NewTransferComplete(DefaultTheme(), DirSend, "Bob", nil, "")
	closed := false
	tc.OnClose = func() { closed = true }

	tc, _ = tc.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !closed {
		t.Error("expected OnClose on esc")
	}
}

func TestTransferComplete_View_Recv(t *testing.T) {
	files := []FileInfo{{Name: "test.zip", Size: 1024}}
	tc := NewTransferComplete(DefaultTheme(), DirRecv, "Alice", files, "/tmp/downloads")
	view := tc.View()

	if !strings.Contains(view, "Received") {
		t.Error("view should contain 'Received'")
	}
	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "OPEN FOLDER") {
		t.Error("recv view should contain OPEN FOLDER button")
	}
}

func TestTransferComplete_View_Send(t *testing.T) {
	files := []FileInfo{{Name: "test.zip", Size: 1024}}
	tc := NewTransferComplete(DefaultTheme(), DirSend, "Bob", files, "")
	view := tc.View()

	if !strings.Contains(view, "Sent") {
		t.Error("view should contain 'Sent'")
	}
	if strings.Contains(view, "OPEN FOLDER") {
		t.Error("send view should not contain OPEN FOLDER button")
	}
}
