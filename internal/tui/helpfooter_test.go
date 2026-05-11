package tui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
)

func TestHelpFooter_PeerListBindings(t *testing.T) {
	h := NewHelpFooter()
	h.SetWidth(120)

	view := h.View(StatePeerList, false)
	for _, expected := range []string{"Navigate", "Send file", "Send Text", "Pair Device", "Join Room", "Rename", "Quit"} {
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
		StatePairing, StatePairedDevices, StateRename,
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

// TestKeyMapForState_ReturnsCorrectType verifies that keyMapForState returns
// the expected key map type for each state.
func TestKeyMapForState_ReturnsCorrectType(t *testing.T) {
	tests := []struct {
		name           string
		state          State
		popoverVisible bool
		wantType       string
	}{
		{"PeerList", StatePeerList, false, "PeerListKeys"},
		{"FilePicker", StateFilePicker, false, "FilePickerKeys"},
		{"TransferRequest", StateTransferRequest, false, "TransferRequestKeys"},
		{"TransferProgress", StateTransferProgress, false, "TransferProgressKeys"},
		{"TransferComplete", StateTransferComplete, false, "TransferCompleteKeys"},
		{"TextSend", StateTextSend, false, "TextSendKeys"},
		{"TextReceive", StateTextReceive, false, "TextReceiveKeys"},
		{"Pairing", StatePairing, false, "PairingKeys"},
		{"PairedDevices", StatePairedDevices, false, "PairedDevicesKeys"},
		{"Rename", StateRename, false, "RenameKeys"},
		{"PopoverOverride", StatePeerList, true, "PopoverKeys"},
		{"DefaultFallback", State(99), false, "DefaultKeys"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			km := keyMapForState(tt.state, tt.popoverVisible)
			var gotType string
			switch km.(type) {
			case PeerListKeys:
				gotType = "PeerListKeys"
			case FilePickerKeys:
				gotType = "FilePickerKeys"
			case TransferRequestKeys:
				gotType = "TransferRequestKeys"
			case TransferProgressKeys:
				gotType = "TransferProgressKeys"
			case TransferCompleteKeys:
				gotType = "TransferCompleteKeys"
			case TextSendKeys:
				gotType = "TextSendKeys"
			case TextReceiveKeys:
				gotType = "TextReceiveKeys"
			case PairingKeys:
				gotType = "PairingKeys"
			case PairedDevicesKeys:
				gotType = "PairedDevicesKeys"
			case RenameKeys:
				gotType = "RenameKeys"
			case PopoverKeys:
				gotType = "PopoverKeys"
			case DefaultKeys:
				gotType = "DefaultKeys"
			default:
				gotType = "unknown"
			}
			if gotType != tt.wantType {
				t.Errorf("keyMapForState(%d, %v) = %s, want %s", tt.state, tt.popoverVisible, gotType, tt.wantType)
			}
		})
	}
}

// TestKeyMapBindingDescriptions verifies that each key map's ShortHelp returns
// bindings with the expected descriptions.
func TestKeyMapBindingDescriptions(t *testing.T) {
	tests := []struct {
		name     string
		km       help.KeyMap
		wantDesc []string
	}{
		{
			"PeerList",
			peerListKeys,
			[]string{"Navigate", "Send file", "Send Text", "Pair Device", "Join Room", "Rename", "Quit"},
		},
		{
			"FilePicker",
			filePickerKeys,
			[]string{"Navigate", "Select", "Toggle", "Send", "Cancel"},
		},
		{
			"TransferRequest",
			transferRequestKeys,
			[]string{"Switch", "Confirm", "Reject"},
		},
		{
			"TransferProgress",
			transferProgressKeys,
			[]string{"Cancel"},
		},
		{
			"TransferComplete",
			transferCompleteKeys,
			[]string{"Switch", "Confirm", "Close"},
		},
		{
			"TextSend",
			textSendKeys,
			[]string{"Send", "Cancel"},
		},
		{
			"TextReceive",
			textReceiveKeys,
			[]string{"Copy", "Close"},
		},
		{
			"Pairing",
			pairingKeys,
			[]string{"Switch", "Confirm", "Cancel"},
		},
		{
			"PairedDevices",
			pairedDevicesKeys,
			[]string{"Navigate", "Auto-accept", "Unpair", "Close"},
		},
		{
			"Rename",
			renameKeys,
			[]string{"Rename", "Cancel"},
		},
		{
			"Popover",
			popoverKeys,
			[]string{"Switch", "Confirm", "Close"},
		},
		{
			"Default",
			defaultKeys,
			[]string{"Back", "Quit"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bindings := tt.km.ShortHelp()
			if len(bindings) != len(tt.wantDesc) {
				t.Fatalf("got %d bindings, want %d", len(bindings), len(tt.wantDesc))
			}
			for i, b := range bindings {
				desc := b.Help().Desc
				if desc != tt.wantDesc[i] {
					t.Errorf("binding[%d] desc = %q, want %q", i, desc, tt.wantDesc[i])
				}
			}
		})
	}
}

// TestKeyMapBindingKeys verifies that key bindings have the correct trigger keys.
func TestKeyMapBindingKeys(t *testing.T) {
	tests := []struct {
		name     string
		binding  key.Binding
		wantKeys []string
	}{
		{"PeerList.Navigate", peerListKeys.Navigate, []string{"up", "down"}},
		{"PeerList.Enter", peerListKeys.Enter, []string{"enter"}},
		{"PeerList.Text", peerListKeys.Text, []string{"t"}},
		{"PeerList.Quit", peerListKeys.Quit, []string{"q"}},
		{"FilePicker.Space", filePickerKeys.Space, []string{" "}},
		{"TextSend.Send", textSendKeys.Send, []string{"ctrl+enter"}},
		{"TextReceive.Copy", textReceiveKeys.Copy, []string{"c"}},
		{"PairedDevices.AutoAccept", pairedDevicesKeys.AutoAccept, []string{"a"}},
		{"PairedDevices.Unpair", pairedDevicesKeys.Unpair, []string{"d"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := tt.binding.Keys()
			if len(keys) != len(tt.wantKeys) {
				t.Fatalf("got %d keys, want %d", len(keys), len(tt.wantKeys))
			}
			for i, k := range keys {
				if k != tt.wantKeys[i] {
					t.Errorf("key[%d] = %q, want %q", i, k, tt.wantKeys[i])
				}
			}
		})
	}
}
