package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

func TestDevicePairing_New(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	if dp == nil {
		t.Fatal("NewDevicePairing returned nil")
	}
	if dp.mode != PairModeInitiate {
		t.Errorf("expected PairModeInitiate, got %d", dp.mode)
	}
	if dp.form == nil {
		t.Error("expected form to be non-nil")
	}
}

func TestDevicePairing_SetInitiated(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret123")

	if dp.pairKey != "123456" {
		t.Errorf("expected 123456, got %s", dp.pairKey)
	}
	if !dp.waiting {
		t.Error("expected waiting=true")
	}
	if dp.qrString == "" {
		t.Error("expected QR string to be generated")
	}
}

func TestDevicePairing_SetJoinMode(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")
	dp.SetJoinMode()

	if dp.mode != PairModeJoin {
		t.Error("expected PairModeJoin")
	}
	if dp.pairKey != "" {
		t.Error("expected empty pairKey")
	}
	if dp.qrString != "" {
		t.Error("expected empty qrString")
	}
	if dp.form == nil {
		t.Error("expected form to be rebuilt")
	}
}

func TestDevicePairing_SetError(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.waiting = true
	dp.SetError("invalid code")

	if dp.error != "invalid code" {
		t.Errorf("expected 'invalid code', got %q", dp.error)
	}
	if dp.waiting {
		t.Error("expected waiting=false after error")
	}
}

func TestDevicePairing_EscProducesActionClose(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.Init()

	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestDevicePairing_InitiateEscProducesActionClose(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")

	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestDevicePairing_InitiateEnterProducesActionClose(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")
	dp.Init()

	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestDevicePairing_JoinFormSubmitProducesActionJoinPairing(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.joinKey = "654321"
	dp.confirm = true
	dp.form.State = huh.StateCompleted

	action, _ := dp.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	join, ok := action.(ActionJoinPairing)
	if !ok {
		t.Fatalf("expected ActionJoinPairing, got %T", action)
	}
	if join.Key != "654321" {
		t.Errorf("expected '654321', got %q", join.Key)
	}
}

func TestDevicePairing_JoinFormCancelProducesActionClose(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.joinKey = "654321"
	dp.confirm = false
	dp.form.State = huh.StateCompleted

	action, _ := dp.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestDevicePairing_JoinFormAbortProducesActionClose(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.form.State = huh.StateAborted

	action, _ := dp.HandleMsg(tea.WindowSizeMsg{Width: 80, Height: 24})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestDevicePairing_FormSubmitCmdIsNil(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	if dp.form.SubmitCmd != nil {
		t.Error("join form SubmitCmd should be nil to prevent bubbletea quit")
	}
	if dp.form.CancelCmd != nil {
		t.Error("join form CancelCmd should be nil to prevent bubbletea quit")
	}
	if dp.initiateForm.SubmitCmd != nil {
		t.Error("initiate form SubmitCmd should be nil to prevent bubbletea quit")
	}
	if dp.initiateForm.CancelCmd != nil {
		t.Error("initiate form CancelCmd should be nil to prevent bubbletea quit")
	}
}

func TestDevicePairing_RenderInitiate(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")
	dp.Init()

	view := dp.Render(80, 24)
	if !strings.Contains(view, "1 2 3 4 5 6") {
		t.Error("view should contain spaced pair key")
	}
	if !strings.Contains(view, "Cancel") {
		t.Error("view should contain Cancel option")
	}
	if !strings.Contains(view, "Pair Device") {
		t.Error("view should contain title")
	}
	if !strings.Contains(view, "Waiting for other device") {
		t.Error("view should show waiting message")
	}
}

func TestDevicePairing_RenderJoin(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.Init()

	view := dp.Render(80, 24)
	if !strings.Contains(view, "Enter pairing code") {
		t.Error("view should contain input title")
	}
	if !strings.Contains(view, "Join") {
		t.Error("view should contain Join button")
	}
	if !strings.Contains(view, "Cancel") {
		t.Error("view should contain Cancel button")
	}
}

func TestDevicePairing_RenderError(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")
	dp.SetError("rate limited")

	view := dp.Render(80, 24)
	if !strings.Contains(view, "rate limited") {
		t.Error("view should contain error message")
	}
}

func TestDevicePairing_RenderJoinError(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.SetError("invalid key")
	dp.Init()

	view := dp.Render(80, 24)
	if !strings.Contains(view, "invalid key") {
		t.Error("view should contain error message in join mode")
	}
}

func TestDevicePairing_InitReturnsCmdForInitiateMode(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.mode = PairModeInitiate

	cmd := dp.Init()
	// huh forms return an init command for setting up field focus.
	if cmd == nil {
		t.Error("expected non-nil cmd for initiate mode Init()")
	}
}

func TestDevicePairing_InitReturnsCmdForJoinMode(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()

	cmd := dp.Init()
	// huh forms return an init command for setting up field focus.
	if cmd == nil {
		t.Error("expected non-nil cmd for join mode Init()")
	}
}

func TestDevicePairing_SetJoinModeRebuildsForm(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.joinKey = "999999"
	dp.SetJoinMode()

	if dp.joinKey != "" {
		t.Error("expected joinKey to be reset after SetJoinMode")
	}
}

func TestDevicePairing_GenerateQRNoPairingURL(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	// No PairingURL function set.
	dp.SetInitiated("123456", "secret")

	if dp.qrString != "" {
		t.Error("expected empty qrString when PairingURL is nil")
	}
}

func TestDevicePairing_GenerateQREmptyKey(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.pairKey = ""
	dp.generateQR()

	if dp.qrString != "" {
		t.Error("expected empty qrString for empty pairKey")
	}
}
