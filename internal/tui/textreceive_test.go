package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTextReceive_New(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "Hello world")
	if tr.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", tr.peerName)
	}
	if tr.text != "Hello world" {
		t.Errorf("expected 'Hello world', got %q", tr.text)
	}
}

func TestTextReceive_TabCycles(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hi")

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tr.focusBtn != 1 {
		t.Errorf("expected focus 1, got %d", tr.focusBtn)
	}

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tr.focusBtn != 0 {
		t.Errorf("expected focus 0 (wrap), got %d", tr.focusBtn)
	}
}

func TestTextReceive_Close(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hi")
	closed := false
	tr.OnClose = func() { closed = true }

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !closed {
		t.Error("expected OnClose on enter with focus 0")
	}
}

func TestTextReceive_Copy(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hello")
	copiedText := ""
	tr.OnCopy = func(text string) { copiedText = text }

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: 'c'})
	if copiedText != "hello" {
		t.Errorf("expected 'hello', got %q", copiedText)
	}
}

func TestTextReceive_CopyViaButton(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hello")
	copiedText := ""
	tr.OnCopy = func(text string) { copiedText = text }
	tr.focusBtn = 1

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if copiedText != "hello" {
		t.Errorf("expected 'hello', got %q", copiedText)
	}
}

func TestTextReceive_EscCloses(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hi")
	closed := false
	tr.OnClose = func() { closed = true }

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !closed {
		t.Error("expected OnClose on esc")
	}
}

func TestTextReceive_View(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "Hello world")
	view := tr.View()

	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "CLOSE") {
		t.Error("view should contain CLOSE button")
	}
	if !strings.Contains(view, "COPY") {
		t.Error("view should contain COPY button")
	}
}
