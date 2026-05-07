package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTextSend_New(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	if ts.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", ts.peerName)
	}
	if ts.peerID != "p1" {
		t.Errorf("expected p1, got %s", ts.peerID)
	}
}

func TestTextSend_EscCancel(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	canceled := false
	ts.OnCancel = func() { canceled = true }

	ts, _ = ts.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !canceled {
		t.Error("expected OnCancel on esc")
	}
}

func TestTextSend_TabCycles(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	if ts.focusBtn != 0 {
		t.Errorf("expected initial focus 0 (textarea), got %d", ts.focusBtn)
	}

	ts, _ = ts.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if ts.focusBtn != 1 {
		t.Errorf("expected focus 1 (send), got %d", ts.focusBtn)
	}

	ts, _ = ts.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if ts.focusBtn != 2 {
		t.Errorf("expected focus 2 (cancel), got %d", ts.focusBtn)
	}

	ts, _ = ts.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if ts.focusBtn != 0 {
		t.Errorf("expected focus 0 (wrap), got %d", ts.focusBtn)
	}
}

func TestTextSend_View(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	view := ts.View()

	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "SEND") {
		t.Error("view should contain SEND button")
	}
	if !strings.Contains(view, "CANCEL") {
		t.Error("view should contain CANCEL button")
	}
}
