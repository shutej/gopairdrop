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
	if dp.codeValue != "" {
		t.Error("expected empty codeValue")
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
	if dp.codeValue != "" {
		t.Error("expected empty codeValue after SetJoinMode")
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

func TestDevicePairing_InitiateEnterCancelProducesActionClose(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")
	dp.Init()

	// buttonIdx defaults to 0 (Cancel), so Enter should produce ActionClose.
	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestDevicePairing_PairButtonWithCodeProducesActionJoinPairing(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.codeValue = "654321"
	dp.buttonIdx = 1 // Pair button

	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	join, ok := action.(ActionJoinPairing)
	if !ok {
		t.Fatalf("expected ActionJoinPairing, got %T", action)
	}
	if join.Key != "654321" {
		t.Errorf("expected '654321', got %q", join.Key)
	}
}

func TestDevicePairing_CancelButtonProducesActionClose(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.codeValue = "654321"
	dp.buttonIdx = 0 // Cancel button

	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestDevicePairing_PairButtonWithoutCodeReturnsNil(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.codeValue = "123" // Only 3 digits, not enough
	dp.buttonIdx = 1     // Pair button

	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if action != nil {
		t.Errorf("expected nil action for incomplete code, got %T", action)
	}
}

func TestDevicePairing_TypingDigitsUpdatesCodeValue(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()

	for _, ch := range "654321" {
		dp.HandleMsg(tea.KeyPressMsg{Text: string(ch)})
	}

	if dp.codeValue != "654321" {
		t.Errorf("expected '654321', got %q", dp.codeValue)
	}
}

func TestDevicePairing_TypingNonDigitsIgnored(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()

	dp.HandleMsg(tea.KeyPressMsg{Text: "a"})
	dp.HandleMsg(tea.KeyPressMsg{Text: "1"})
	dp.HandleMsg(tea.KeyPressMsg{Text: "b"})
	dp.HandleMsg(tea.KeyPressMsg{Text: "2"})

	if dp.codeValue != "12" {
		t.Errorf("expected '12', got %q", dp.codeValue)
	}
}

func TestDevicePairing_BackspaceRemovesLastDigit(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.codeValue = "123"

	dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if dp.codeValue != "12" {
		t.Errorf("expected '12', got %q", dp.codeValue)
	}
}

func TestDevicePairing_MaxDigitsEnforced(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.codeValue = "123456"

	dp.HandleMsg(tea.KeyPressMsg{Text: "7"})
	if dp.codeValue != "123456" {
		t.Errorf("expected '123456' (unchanged), got %q", dp.codeValue)
	}
}

func TestDevicePairing_TabCyclesButtons(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()

	if dp.buttonIdx != 0 {
		t.Fatalf("expected initial buttonIdx 0, got %d", dp.buttonIdx)
	}

	dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if dp.buttonIdx != 1 {
		t.Errorf("expected buttonIdx 1 after tab, got %d", dp.buttonIdx)
	}

	dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if dp.buttonIdx != 0 {
		t.Errorf("expected buttonIdx 0 after wrapping tab, got %d", dp.buttonIdx)
	}
}

func TestDevicePairing_RenderInitiate(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")
	dp.Init()

	view := dp.Render(80, 24)
	if !strings.Contains(view, "1 2 3") {
		t.Error("view should contain spaced pair key first group")
	}
	if !strings.Contains(view, "4 5 6") {
		t.Error("view should contain spaced pair key second group")
	}
	if !strings.Contains(view, "Cancel") {
		t.Error("view should contain Cancel button")
	}
	if !strings.Contains(view, "Pair") {
		t.Error("view should contain Pair button")
	}
	if !strings.Contains(view, "Pair Device") {
		t.Error("view should contain title")
	}
	if !strings.Contains(view, "Waiting for other device") {
		t.Error("view should show waiting message")
	}
	if !strings.Contains(view, "OR") {
		t.Error("view should contain OR divider")
	}
}

func TestDevicePairing_RenderJoin(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.SetJoinMode()
	dp.Init()

	view := dp.Render(80, 24)
	if !strings.Contains(view, "6-digit code") {
		t.Error("view should contain code entry hint text")
	}
	if !strings.Contains(view, "Pair") {
		t.Error("view should contain Pair button")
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

func TestDevicePairing_InitReturnsNil(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	cmd := dp.Init()
	if cmd != nil {
		t.Error("expected nil cmd from Init()")
	}
}

func TestDevicePairing_SetJoinModeResetsCodeValue(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.codeValue = "999999"
	dp.SetJoinMode()

	if dp.codeValue != "" {
		t.Error("expected codeValue to be reset after SetJoinMode")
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

func TestDevicePairing_InitiateCodeEntryProducesJoinPairing(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")

	// Type a 6-digit code in initiate mode.
	for _, ch := range "987654" {
		dp.HandleMsg(tea.KeyPressMsg{Text: string(ch)})
	}

	// Navigate to Pair button and press Enter.
	dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	action, _ := dp.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	join, ok := action.(ActionJoinPairing)
	if !ok {
		t.Fatalf("expected ActionJoinPairing, got %T", action)
	}
	if join.Key != "987654" {
		t.Errorf("expected '987654', got %q", join.Key)
	}
}

func TestDevicePairing_WaitingHiddenWhenCodeEntered(t *testing.T) {
	dp := NewDevicePairing(DefaultTheme())
	dp.PairingURL = func(key string) string { return "https://example.com/pair?key=" + key }
	dp.SetInitiated("123456", "secret")

	// Type a digit — "Waiting" should no longer appear.
	dp.HandleMsg(tea.KeyPressMsg{Text: "1"})
	view := dp.Render(80, 24)
	if strings.Contains(view, "Waiting for other device") {
		t.Error("view should not show waiting message when code is being entered")
	}
}

func TestFormatPairCode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"123456", "1 2 3   4 5 6"},
		{"000000", "0 0 0   0 0 0"},
		{"12", "1 2"},
		{"", ""},
	}
	for _, tt := range tests {
		got := formatPairCode(tt.input)
		if got != tt.want {
			t.Errorf("formatPairCode(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
