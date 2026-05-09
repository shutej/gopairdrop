package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func newTestStatusLine() *StatusLine {
	return NewStatusLine(DefaultTheme())
}

func TestNewStatusLine_Defaults(t *testing.T) {
	s := newTestStatusLine()
	if s.connection != StatusDisconnected {
		t.Errorf("expected StatusDisconnected, got %d", s.connection)
	}
	if s.discovery != DiscoveryNone {
		t.Errorf("expected DiscoveryNone, got %d", s.discovery)
	}
	if s.displayName != "" {
		t.Errorf("expected empty displayName, got %q", s.displayName)
	}
	if s.editMode {
		t.Error("expected editMode false")
	}
}

func TestStatusLine_SetConnectionState(t *testing.T) {
	s := newTestStatusLine()
	s.SetConnectionState(StatusConnected)
	if s.Connection() != StatusConnected {
		t.Errorf("expected StatusConnected, got %d", s.Connection())
	}
	s.SetConnectionState(StatusReconnecting)
	if s.Connection() != StatusReconnecting {
		t.Errorf("expected StatusReconnecting, got %d", s.Connection())
	}
}

func TestStatusLine_SetRoomID(t *testing.T) {
	s := newTestStatusLine()

	s.SetRoomID("abc12")
	if s.PublicRoomCode() != "abc12" {
		t.Errorf("expected 'abc12', got %q", s.PublicRoomCode())
	}
	if s.discovery != DiscoveryPublicRoom {
		t.Errorf("expected DiscoveryPublicRoom, got %d", s.discovery)
	}

	s.SetRoomID("")
	if s.PublicRoomCode() != "" {
		t.Errorf("expected empty room code, got %q", s.PublicRoomCode())
	}
	if s.discovery != DiscoveryIP {
		t.Errorf("expected DiscoveryIP, got %d", s.discovery)
	}
}

func TestStatusLine_SetEditMode(t *testing.T) {
	s := newTestStatusLine()
	s.editInput.SetValue("leftover")

	s.SetEditMode(true)
	if !s.EditMode() {
		t.Error("expected editMode true")
	}
	if s.EditBuffer() != "" {
		t.Errorf("expected editBuffer cleared on enter, got %q", s.EditBuffer())
	}

	s.SetEditMode(false)
	if s.EditMode() {
		t.Error("expected editMode false")
	}
}

func TestStatusLine_SetDisplayName(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("Alice")
	if s.DisplayName() != "Alice" {
		t.Errorf("expected 'Alice', got %q", s.DisplayName())
	}
}

func TestStatusLine_SetDeviceName(t *testing.T) {
	s := newTestStatusLine()
	s.SetDeviceName("MacBook")
	if s.DeviceName() != "MacBook" {
		t.Errorf("expected 'MacBook', got %q", s.DeviceName())
	}
}

func TestStatusLine_Render_Connected(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("TestUser")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	lines := strings.SplitN(result, "\n", 2)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), result)
	}
	if !strings.Contains(lines[0], "TestUser") {
		t.Errorf("expected 'TestUser' on line 1, got %q", lines[0])
	}
	if !strings.Contains(lines[1], "You can be discovered") {
		t.Errorf("expected 'You can be discovered' on line 2, got %q", lines[1])
	}
	if !strings.Contains(lines[1], "on this network") {
		t.Errorf("expected 'on this network' on line 2, got %q", lines[1])
	}
}

func TestStatusLine_Render_Disconnected(t *testing.T) {
	s := newTestStatusLine()
	s.SetConnectionState(StatusDisconnected)

	result := s.Render(80)
	if !strings.Contains(result, "Disconnected") {
		t.Errorf("expected 'Disconnected' in render, got %q", result)
	}
}

func TestStatusLine_Render_Connecting(t *testing.T) {
	s := newTestStatusLine()
	s.SetConnectionState(StatusConnecting)

	result := s.Render(80)
	if !strings.Contains(result, "Connecting") {
		t.Errorf("expected 'Connecting' in render, got %q", result)
	}
}

func TestStatusLine_Render_Reconnecting(t *testing.T) {
	s := newTestStatusLine()
	s.SetConnectionState(StatusReconnecting)

	result := s.Render(80)
	if !strings.Contains(result, "Reconnecting") {
		t.Errorf("expected 'Reconnecting' in render, got %q", result)
	}
}

func TestStatusLine_Render_EmptyDisplayName(t *testing.T) {
	s := newTestStatusLine()
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if !strings.Contains(result, "Unknown") {
		t.Errorf("expected 'Unknown' for empty display name, got %q", result)
	}
}

func TestStatusLine_Render_TruncatesLongName(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("ThisIsAVeryLongDisplayNameThatShouldBeTruncated")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	lines := strings.SplitN(result, "\n", 2)
	if !strings.Contains(lines[0], "...") {
		t.Error("expected truncated display name with ...")
	}
	if len([]rune(lines[0])) > 40 {
		t.Errorf("expected identity line <= 40 runes, got %d: %q", len([]rune(lines[0])), lines[0])
	}
}

func TestStatusLine_Render_DeviceName(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("Alice")
	s.SetDeviceName("MacBook")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if !strings.Contains(result, "Alice (MacBook)") {
		t.Errorf("expected 'Alice (MacBook)' in render, got %q", result)
	}
}

func TestStatusLine_Render_EmptyDeviceName(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("Alice")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	lines := strings.SplitN(result, "\n", 2)
	if strings.Contains(lines[0], "(") {
		t.Errorf("expected no parentheses when deviceName is empty, got %q", lines[0])
	}
}

func TestStatusLine_Render_InPublicRoom(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("TestUser")
	s.SetConnectionState(StatusConnected)
	s.SetRoomID("abc12")

	result := s.Render(80)
	if !strings.Contains(result, "in room ABC12") {
		t.Errorf("expected 'in room ABC12' in render, got %q", result)
	}
	if !strings.Contains(result, "on this network") {
		t.Errorf("expected 'on this network' in render, got %q", result)
	}
}

func TestStatusLine_Render_WithPairedDevices(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("TestUser")
	s.SetConnectionState(StatusConnected)
	s.SetHasPairedDevices(true)

	result := s.Render(80)
	lines := strings.SplitN(result, "\n", 2)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), result)
	}
	if !strings.Contains(lines[1], "by paired devices") {
		t.Errorf("expected 'by paired devices' on line 2, got %q", lines[1])
	}
	if !strings.Contains(lines[1], "on this network") {
		t.Errorf("expected 'on this network' on line 2, got %q", lines[1])
	}
}

func TestStatusLine_Render_WithPairedDevicesAndRoom(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("TestUser")
	s.SetConnectionState(StatusConnected)
	s.SetRoomID("abc12")
	s.SetHasPairedDevices(true)

	result := s.Render(80)
	lines := strings.SplitN(result, "\n", 2)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), result)
	}
	if !strings.Contains(lines[1], "on this network") {
		t.Errorf("expected 'on this network' on line 2, got %q", lines[1])
	}
	if !strings.Contains(lines[1], "in room ABC12") {
		t.Errorf("expected 'in room ABC12' on line 2, got %q", lines[1])
	}
	if !strings.Contains(lines[1], "by paired devices") {
		t.Errorf("expected 'by paired devices' on line 2, got %q", lines[1])
	}
}

func TestStatusLine_Render_NoPairedDevices(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("TestUser")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if strings.Contains(result, "by paired devices") {
		t.Errorf("expected no 'by paired devices' when hasPairedDevices is false, got %q", result)
	}
}

func TestStatusLine_Render_EditMode(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)
	s.editInput.SetValue("new")

	result := s.Render(80)
	if !strings.Contains(result, "> new_") {
		t.Errorf("expected '> new_' in edit mode render, got %q", result)
	}
}

func TestStatusLine_Render_TwoLines(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("Alice")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	lines := strings.SplitN(result, "\n", 2)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), result)
	}
	if lines[0] != "Alice" {
		t.Errorf("expected line 1 to be 'Alice', got %q", lines[0])
	}
}

func TestStatusLine_Render_ConnectedWithDeviceAndRoom(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("Bob")
	s.SetDeviceName("PC")
	s.SetConnectionState(StatusConnected)
	s.SetRoomID("xyz99")

	result := s.Render(60)
	lines := strings.SplitN(result, "\n", 2)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), result)
	}
	if !strings.Contains(lines[0], "Bob (PC)") {
		t.Errorf("expected 'Bob (PC)' on line 1, got %q", lines[0])
	}
	if !strings.Contains(lines[1], "in room XYZ99") {
		t.Errorf("expected 'in room XYZ99' on line 2, got %q", lines[1])
	}
}

func TestStatusLine_Render_DisconnectedShowsStatus(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("Carol")
	s.SetConnectionState(StatusDisconnected)

	result := s.Render(50)
	if !strings.Contains(result, "Carol") {
		t.Errorf("expected 'Carol' in render, got %q", result)
	}
	if !strings.Contains(result, "Disconnected") {
		t.Errorf("expected 'Disconnected' in render, got %q", result)
	}
}

func TestStatusLine_HandleKeyPress_NotInEditMode(t *testing.T) {
	s := newTestStatusLine()
	result, cmd := s.HandleKeyPress(tea.KeyPressMsg{Code: 'a'})
	if result != StatusLineNoAction {
		t.Errorf("expected StatusLineNoAction, got %d", result)
	}
	if cmd != nil {
		t.Error("expected nil cmd when not in edit mode")
	}
}

func TestStatusLine_HandleKeyPress_TypeCharacters(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)

	s.HandleKeyPress(tea.KeyPressMsg{Code: 'h'})
	s.HandleKeyPress(tea.KeyPressMsg{Code: 'i'})

	if s.EditBuffer() != "hi" {
		t.Errorf("expected editBuffer 'hi', got %q", s.EditBuffer())
	}
	if !s.editMode {
		t.Error("expected still in edit mode")
	}
}

func TestStatusLine_HandleKeyPress_Backspace(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)
	s.editInput.SetValue("abc")

	s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyBackspace})

	if s.EditBuffer() != "ab" {
		t.Errorf("expected editBuffer 'ab', got %q", s.EditBuffer())
	}
}

func TestStatusLine_HandleKeyPress_BackspaceEmpty(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)

	s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyBackspace})

	if s.EditBuffer() != "" {
		t.Errorf("expected empty editBuffer, got %q", s.EditBuffer())
	}
}

func TestStatusLine_HandleKeyPress_Enter_ValidName(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)
	s.editInput.SetValue("NewName")

	result, _ := s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyEnter})

	if result != StatusLineNameSubmitted {
		t.Errorf("expected StatusLineNameSubmitted, got %d", result)
	}
	if s.editMode {
		t.Error("expected edit mode to be false after enter")
	}
	if s.SubmittedName() != "NewName" {
		t.Errorf("expected SubmittedName 'NewName', got %q", s.SubmittedName())
	}
}

func TestStatusLine_HandleKeyPress_Enter_EmptyBuffer(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)

	result, _ := s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyEnter})

	if result != StatusLineNameSubmitted {
		t.Errorf("expected StatusLineNameSubmitted for empty name, got %d", result)
	}
	if s.editMode {
		t.Error("expected edit mode to be false")
	}
	if s.SubmittedName() != "" {
		t.Errorf("expected empty SubmittedName, got %q", s.SubmittedName())
	}
}

func TestStatusLine_HandleKeyPress_Enter_WhitespaceOnly(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)
	s.editInput.SetValue("   ")

	result, _ := s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyEnter})

	if result != StatusLineNameSubmitted {
		t.Errorf("expected StatusLineNameSubmitted for whitespace-only name, got %d", result)
	}
	if s.SubmittedName() != "" {
		t.Errorf("expected empty SubmittedName after trim, got %q", s.SubmittedName())
	}
}

func TestStatusLine_HandleKeyPress_Escape(t *testing.T) {
	s := newTestStatusLine()
	s.SetEditMode(true)
	s.editInput.SetValue("partial")

	result, _ := s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyEsc})

	if result != StatusLineEditCanceled {
		t.Errorf("expected StatusLineEditCanceled, got %d", result)
	}
	if s.editMode {
		t.Error("expected edit mode to be false after escape")
	}
	if s.EditBuffer() != "" {
		t.Errorf("expected editBuffer cleared, got %q", s.EditBuffer())
	}
}

func TestStatusLine_HandleKeyPress_FullEditCycle(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("OldName")

	// Enter edit mode.
	s.SetEditMode(true)
	if s.EditBuffer() != "" {
		t.Errorf("expected empty editBuffer after SetEditMode, got %q", s.EditBuffer())
	}

	// Type a new name.
	for _, ch := range "Bob" {
		s.HandleKeyPress(tea.KeyPressMsg{Code: ch})
	}

	if s.EditBuffer() != "Bob" {
		t.Errorf("expected editBuffer 'Bob', got %q", s.EditBuffer())
	}

	// Submit.
	result, _ := s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyEnter})
	if result != StatusLineNameSubmitted {
		t.Errorf("expected StatusLineNameSubmitted, got %d", result)
	}
	if s.SubmittedName() != "Bob" {
		t.Errorf("expected SubmittedName 'Bob', got %q", s.SubmittedName())
	}
	// The caller (app) would then call s.SetDisplayName("Bob").
}

func TestStatusLine_HandleKeyPress_BackspaceMultiByteRune(t *testing.T) {
	tests := []struct {
		name   string
		buffer string
		want   string
	}{
		{"emoji", "hello😀", "hello"},
		{"CJK", "你好世界", "你好世"},
		{"emoji only", "🎉", ""},
		{"mixed ascii and emoji", "a🐱b", "a🐱"},
		{"two emoji", "😀🎉", "😀"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStatusLine()
			s.SetEditMode(true)
			s.editInput.SetValue(tt.buffer)

			s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyBackspace})

			if s.EditBuffer() != tt.want {
				t.Errorf("expected editBuffer %q, got %q", tt.want, s.EditBuffer())
			}
		})
	}
}

func TestStatusLine_HandleKeyPress_TypeMultiByteRune(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"emoji", "😀", "😀"},
		{"CJK char", "你", "你"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStatusLine()
			s.SetEditMode(true)

			s.HandleKeyPress(tea.KeyPressMsg{Code: -1, Text: tt.text})

			if s.EditBuffer() != tt.want {
				t.Errorf("expected editBuffer %q, got %q", tt.want, s.EditBuffer())
			}
		})
	}
}

func TestStatusLine_HandleKeyPress_RejectsControlCharacters(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"null byte", "\x00"},
		{"bell", "\x07"},
		{"tab", "\t"},
		{"newline", "\n"},
		{"carriage return", "\r"},
		{"escape", "\x1b"},
		{"delete", "\x7f"},
		{"zero-width space", "\u200b"},
		{"zero-width joiner", "\u200d"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStatusLine()
			s.SetEditMode(true)

			s.HandleKeyPress(tea.KeyPressMsg{Code: -1, Text: tt.text})

			if s.EditBuffer() != "" {
				t.Errorf("expected empty editBuffer for %s input, got %q", tt.name, s.EditBuffer())
			}
		})
	}
}

func TestStatusLine_HandleKeyPress_AcceptsPrintableCharacters(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"ascii letter", "a", "a"},
		{"digit", "5", "5"},
		{"punctuation", "!", "!"},
		{"CJK char", "你", "你"},
		{"emoji", "😀", "😀"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStatusLine()
			s.SetEditMode(true)

			s.HandleKeyPress(tea.KeyPressMsg{Code: -1, Text: tt.text})

			if s.EditBuffer() != tt.want {
				t.Errorf("expected editBuffer %q, got %q", tt.want, s.EditBuffer())
			}
		})
	}
}

func TestStatusLine_Render_TruncatesMultiByteNames(t *testing.T) {
	tests := []struct {
		name        string
		displayName string
		wantSuffix  string
	}{
		{
			"CJK name exceeding 40 runes",
			"这是一个非常非常非常长的中文显示名称超过了二十五个字符的限制要截断加更多文字来超过四十个",
			"...",
		},
		{
			"emoji name exceeding 40 runes",
			"😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀",
			"...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStatusLine()
			s.SetDisplayName(tt.displayName)
			s.SetConnectionState(StatusConnected)

			result := s.Render(80)
			lines := strings.SplitN(result, "\n", 2)

			if !strings.Contains(lines[0], tt.wantSuffix) {
				t.Errorf("expected %q in identity line, got %q", tt.wantSuffix, lines[0])
			}

			// Verify the truncated name portion is valid UTF-8.
			for _, r := range lines[0] {
				if r == '\uFFFD' {
					t.Errorf("found replacement character U+FFFD in truncated name %q, indicates corrupt multi-byte char", lines[0])
					break
				}
			}
		})
	}
}

func TestStatusLine_Render_ShortMultiByteNameNotTruncated(t *testing.T) {
	s := newTestStatusLine()
	s.SetDisplayName("你好世界")
	s.SetConnectionState(StatusDisconnected)

	result := s.Render(80)
	lines := strings.SplitN(result, "\n", 2)
	if !strings.Contains(lines[0], "你好世界") {
		t.Errorf("expected full name in identity line, got %q", lines[0])
	}
	if strings.HasSuffix(lines[0], "...") {
		t.Errorf("short multi-byte name should not be truncated, got %q", lines[0])
	}
}
