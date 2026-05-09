package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

func TestTextSend_New(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	if ts.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", ts.peerName)
	}
	if ts.peerID != "p1" {
		t.Errorf("expected p1, got %s", ts.peerID)
	}
	if ts.form == nil {
		t.Error("expected form to be non-nil")
	}
}

func TestTextSend_Render(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	ts.Init()
	view := ts.Render(80, 24)

	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "Send") {
		t.Error("view should contain Send button")
	}
	if !strings.Contains(view, "Cancel") {
		t.Error("view should contain Cancel button")
	}
}

func TestTextSend_EscProducesActionClose(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	ts.Init()

	action, _ := ts.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTextSend_SubmitWithConfirmProducesActionSendText(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	ts.text = "hello world"
	ts.confirm = true
	ts.form.State = huh.StateCompleted

	action, _ := ts.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	sendText, ok := action.(ActionSendText)
	if !ok {
		t.Fatalf("expected ActionSendText, got %T", action)
	}
	if sendText.Text != "hello world" {
		t.Errorf("expected 'hello world', got %q", sendText.Text)
	}
}

func TestTextSend_SubmitWithCancelProducesActionClose(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	ts.text = "hello world"
	ts.confirm = false
	ts.form.State = huh.StateCompleted

	action, _ := ts.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTextSend_AbortProducesActionClose(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	ts.form.State = huh.StateAborted

	action, _ := ts.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTextSend_EmptyTextSubmitProducesActionClose(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	ts.text = "   " // whitespace only
	ts.confirm = true
	ts.form.State = huh.StateCompleted

	action, _ := ts.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose for empty text, got %T", action)
	}
}

func TestTextSend_FormNotCompletedReturnsNoAction(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	ts.Init()

	// Send a window size message (non-key, non-terminal state).
	action, _ := ts.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	if action != nil {
		t.Errorf("expected nil action while form is in normal state, got %T", action)
	}
}

func TestTextSend_SubmitCmdIsNil(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")
	if ts.form.SubmitCmd != nil {
		t.Error("SubmitCmd should be nil to prevent bubbletea quit")
	}
	if ts.form.CancelCmd != nil {
		t.Error("CancelCmd should be nil to prevent bubbletea quit")
	}
}

// TestTextSend_TextareaAcceptsInput verifies that after Init and processing
// internal commands, the textarea accepts typed characters.
func TestTextSend_TextareaAcceptsInput(t *testing.T) {
	ts := NewTextSend(DefaultTheme(), "p1", "Alice")

	// Initialize the form — this returns a cmd that produces internal messages.
	cmd := ts.Init()

	// Drain all commands through the form, simulating the Bubbletea runtime.
	for cmd != nil {
		msg := cmd()
		if msg == nil {
			break
		}
		_, cmd = ts.HandleMsg(msg)
	}

	// Give it a window size so it can render.
	_, cmd = ts.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	for cmd != nil {
		msg := cmd()
		if msg == nil {
			break
		}
		_, cmd = ts.HandleMsg(msg)
	}

	// Now type "Hi" into the textarea.
	_, _ = ts.HandleMsg(tea.KeyPressMsg{Code: -1, Text: "H"})
	// Don't drain cmd here — it's a cursor blink timer.
	_, _ = ts.HandleMsg(tea.KeyPressMsg{Code: -1, Text: "i"})

	if !strings.Contains(ts.text, "Hi") {
		t.Errorf("expected textarea to contain 'Hi', got %q", ts.text)
	}
}
