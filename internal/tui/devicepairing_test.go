package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestDevicePairing_New(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	if dp == nil {
		t.Fatal("NewDevicePairing returned nil")
	}
	if dp.mode != PairModeInitiate {
		t.Errorf("expected PairModeInitiate, got %d", dp.mode)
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

func TestDevicePairing_TabCycles(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())

	dp, _ = dp.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if dp.focusBtn != 1 {
		t.Errorf("expected focus 1, got %d", dp.focusBtn)
	}

	dp, _ = dp.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if dp.focusBtn != 0 {
		t.Errorf("expected focus 0 (wrap), got %d", dp.focusBtn)
	}
}

func TestDevicePairing_Cancel(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	canceled := false
	dp.OnCancel = func() { canceled = true }

	dp, _ = dp.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !canceled {
		t.Error("expected OnCancel on esc")
	}
}

func TestDevicePairing_Typing(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()

	for _, ch := range []rune{'1', '2', '3', '4', '5', '6'} {
		dp, _ = dp.handleKey(tea.KeyPressMsg{Text: string(ch)})
	}

	code := dp.getCode()
	if code != "123456" {
		t.Errorf("expected 123456, got %s", code)
	}
}

func TestDevicePairing_Join(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()

	for _, ch := range []rune{'1', '2', '3', '4', '5', '6'} {
		dp, _ = dp.handleKey(tea.KeyPressMsg{Text: string(ch)})
	}

	joinedCode := ""
	dp.OnJoin = func(code string) { joinedCode = code }
	dp.focusBtn = 1

	dp, _ = dp.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if joinedCode != "123456" {
		t.Errorf("expected 123456, got %s", joinedCode)
	}
}

func TestDevicePairing_Backspace(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()

	dp, _ = dp.handleKey(tea.KeyPressMsg{Text: "1"})
	dp, _ = dp.handleKey(tea.KeyPressMsg{Text: "2"})
	dp, _ = dp.handleKey(tea.KeyPressMsg{Code: tea.KeyBackspace})

	if dp.focusInput != 1 {
		t.Errorf("expected focusInput 1 after backspace, got %d", dp.focusInput)
	}
}

func TestDevicePairing_View(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")
	dp.width = 80
	dp.height = 24

	view := dp.View()
	if !strings.Contains(view, "1 2 3 4 5 6") {
		t.Error("view should contain spaced pair key")
	}
	if !strings.Contains(view, "CANCEL") {
		t.Error("view should contain CANCEL button")
	}
	if !strings.Contains(view, "JOIN") {
		t.Error("view should contain JOIN button")
	}
}
