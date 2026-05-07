package tui

import (
	"strings"
	"testing"
)

func TestHelpFooter_PeerListBindings(t *testing.T) {
	h := NewHelpFooter()
	h.SetWidth(120)

	view := h.View(StatePeerList, false)
	for _, expected := range []string{"Navigate", "Send file", "Text", "Pair", "Room", "Quit"} {
		if !strings.Contains(view, expected) {
			t.Errorf("expected %q in peer list footer, got %q", expected, view)
		}
	}
}

func TestHelpFooter_FilePickerBindings(t *testing.T) {
	h := NewHelpFooter()
	h.SetWidth(120)

	view := h.View(StateFilePicker, false)
	for _, expected := range []string{"Navigate", "Select", "Toggle", "Send", "Cancel"} {
		if !strings.Contains(view, expected) {
			t.Errorf("expected %q in file picker footer, got %q", expected, view)
		}
	}
}

func TestHelpFooter_PopoverOverridesState(t *testing.T) {
	h := NewHelpFooter()
	h.SetWidth(120)

	view := h.View(StatePeerList, true) // popover visible
	if !strings.Contains(view, "Close") {
		t.Errorf("expected 'Close' for popover, got %q", view)
	}
	// Should NOT have peer list specific bindings.
	if strings.Contains(view, "Room") {
		t.Errorf("popover footer should not contain 'Room', got %q", view)
	}
}

func TestHelpFooter_AllStatesProduceOutput(t *testing.T) {
	h := NewHelpFooter()
	h.SetWidth(120)

	states := []State{
		StatePeerList, StateFilePicker, StateTransferRequest,
		StateTransferProgress, StateTransferComplete,
		StateTextSend, StateTextReceive,
		StatePairing, StatePairedDevices, StatePublicRoom,
	}

	for _, s := range states {
		view := h.View(s, false)
		if view == "" {
			t.Errorf("expected non-empty footer for state %d", s)
		}
	}
}

func TestHelpFooter_TextSend(t *testing.T) {
	h := NewHelpFooter()
	h.SetWidth(120)

	view := h.View(StateTextSend, false)
	if !strings.Contains(view, "Send") {
		t.Errorf("expected 'Send' in text send footer, got %q", view)
	}
	if !strings.Contains(view, "Cancel") {
		t.Errorf("expected 'Cancel' in text send footer, got %q", view)
	}
}
