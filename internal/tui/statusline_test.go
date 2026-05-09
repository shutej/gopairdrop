package tui

import (
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

func TestNewStatusLine_Defaults(t *testing.T) {
	s := NewStatusLine()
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
	s := NewStatusLine()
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
	s := NewStatusLine()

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
	s := NewStatusLine()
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
	s := NewStatusLine()
	s.SetDisplayName("Alice")
	if s.DisplayName() != "Alice" {
		t.Errorf("expected 'Alice', got %q", s.DisplayName())
	}
}

func TestStatusLine_SetDeviceName(t *testing.T) {
	s := NewStatusLine()
	s.SetDeviceName("MacBook")
	if s.DeviceName() != "MacBook" {
		t.Errorf("expected 'MacBook', got %q", s.DeviceName())
	}
}

func TestStatusLine_Render_Connected(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("TestUser")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if !strings.Contains(result, "TestUser") {
		t.Errorf("expected 'TestUser' in render, got %q", result)
	}
	if !strings.Contains(result, "● Visible") {
		t.Errorf("expected '● Visible' in render, got %q", result)
	}
	if !strings.Contains(result, "[JOIN...]") {
		t.Errorf("expected '[JOIN...]' in render, got %q", result)
	}
}

func TestStatusLine_Render_Disconnected(t *testing.T) {
	s := NewStatusLine()
	s.SetConnectionState(StatusDisconnected)

	result := s.Render(80)
	if !strings.Contains(result, "Disconnected") {
		t.Errorf("expected 'Disconnected' in render, got %q", result)
	}
}

func TestStatusLine_Render_Connecting(t *testing.T) {
	s := NewStatusLine()
	s.SetConnectionState(StatusConnecting)

	result := s.Render(80)
	if !strings.Contains(result, "Connecting") {
		t.Errorf("expected 'Connecting' in render, got %q", result)
	}
}

func TestStatusLine_Render_Reconnecting(t *testing.T) {
	s := NewStatusLine()
	s.SetConnectionState(StatusReconnecting)

	result := s.Render(80)
	if !strings.Contains(result, "Reconnecting") {
		t.Errorf("expected 'Reconnecting' in render, got %q", result)
	}
}

func TestStatusLine_Render_EmptyDisplayName(t *testing.T) {
	s := NewStatusLine()
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if !strings.Contains(result, "Unknown") {
		t.Errorf("expected 'Unknown' for empty display name, got %q", result)
	}
}

func TestStatusLine_Render_TruncatesLongName(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("ThisIsAVeryLongDisplayNameThatShouldBeTruncated")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if !strings.Contains(result, "...") {
		t.Error("expected truncated display name with ...")
	}
	// The truncated name should be at most 25 chars.
	parts := strings.SplitN(result, "  ", 2)
	if len(parts[0]) > 25 {
		t.Errorf("expected display name <= 25 chars, got %d: %q", len(parts[0]), parts[0])
	}
}

func TestStatusLine_Render_DeviceName(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("Alice")
	s.SetDeviceName("MacBook")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if !strings.Contains(result, "Alice (MacBook)") {
		t.Errorf("expected 'Alice (MacBook)' in render, got %q", result)
	}
}

func TestStatusLine_Render_EmptyDeviceName(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("Alice")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if strings.Contains(result, "(") {
		t.Errorf("expected no parentheses when deviceName is empty, got %q", result)
	}
}

func TestStatusLine_Render_InPublicRoom(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("TestUser")
	s.SetConnectionState(StatusConnected)
	s.SetRoomID("abc12")

	result := s.Render(80)
	if !strings.Contains(result, "Visible in room ABC12") {
		t.Errorf("expected 'Visible in room ABC12' in render, got %q", result)
	}
	// Should NOT contain [JOIN...] when in a room.
	if strings.Contains(result, "[JOIN...]") {
		t.Error("expected no [JOIN...] when in a room")
	}
}

func TestStatusLine_Render_EditMode(t *testing.T) {
	s := NewStatusLine()
	s.SetEditMode(true)
	s.editInput.SetValue("new")

	result := s.Render(80)
	if !strings.Contains(result, "> new_") {
		t.Errorf("expected '> new_' in edit mode render, got %q", result)
	}
}

func TestStatusLine_Render_NoJoinWhenDisconnected(t *testing.T) {
	s := NewStatusLine()
	s.SetConnectionState(StatusDisconnected)

	result := s.Render(80)
	if strings.Contains(result, "[JOIN...]") {
		t.Error("expected no [JOIN...] when disconnected")
	}
}

func TestStatusLine_Render_ExactWidth(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("Alice")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	if utf8.RuneCountInString(result) != 80 {
		t.Errorf("expected output length 80, got %d: %q", utf8.RuneCountInString(result), result)
	}
}

func TestStatusLine_Render_RightAligned(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("Alice")
	s.SetConnectionState(StatusConnected)

	result := s.Render(80)
	// [JOIN...] should appear at the right edge
	if !strings.HasSuffix(result, "[JOIN...]") {
		t.Errorf("expected [JOIN...] at right edge, got %q", result)
	}
}

func TestStatusLine_Render_NarrowWidth_TruncatesName(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("AVeryLongDisplayName")
	s.SetConnectionState(StatusConnected)

	// Width 40: "  ● Visible  [JOIN...]" = 22 fixed chars,
	// leaving 18 for the name (which fits without truncation at 19 chars).
	// At width 35 the name must be truncated.
	result := s.Render(35)
	if utf8.RuneCountInString(result) > 35 {
		t.Errorf("expected output <= 35 chars, got %d: %q", utf8.RuneCountInString(result), result)
	}
	if !strings.Contains(result, "● Visible") {
		t.Errorf("expected status text preserved, got %q", result)
	}
}

func TestStatusLine_Render_RoomCode_RightAligned(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("Bob")
	s.SetConnectionState(StatusConnected)
	s.SetRoomID("xyz99")

	result := s.Render(60)
	if !strings.HasSuffix(result, "Visible in room XYZ99") {
		t.Errorf("expected room code at right edge, got %q", result)
	}
	if utf8.RuneCountInString(result) != 60 {
		t.Errorf("expected output length 60, got %d: %q", utf8.RuneCountInString(result), result)
	}
}

func TestStatusLine_Render_NoRightText_PadsToWidth(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("Carol")
	s.SetConnectionState(StatusDisconnected)

	result := s.Render(50)
	if utf8.RuneCountInString(result) != 50 {
		t.Errorf("expected output length 50, got %d: %q", utf8.RuneCountInString(result), result)
	}
	// Should contain the content left-aligned with trailing spaces
	if !strings.Contains(result, "Carol") {
		t.Errorf("expected 'Carol' in render, got %q", result)
	}
}

func TestStatusLine_HandleKeyPress_NotInEditMode(t *testing.T) {
	s := NewStatusLine()
	result, cmd := s.HandleKeyPress(tea.KeyPressMsg{Code: 'a'})
	if result != StatusLineNoAction {
		t.Errorf("expected StatusLineNoAction, got %d", result)
	}
	if cmd != nil {
		t.Error("expected nil cmd when not in edit mode")
	}
}

func TestStatusLine_HandleKeyPress_TypeCharacters(t *testing.T) {
	s := NewStatusLine()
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
	s := NewStatusLine()
	s.SetEditMode(true)
	s.editInput.SetValue("abc")

	s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyBackspace})

	if s.EditBuffer() != "ab" {
		t.Errorf("expected editBuffer 'ab', got %q", s.EditBuffer())
	}
}

func TestStatusLine_HandleKeyPress_BackspaceEmpty(t *testing.T) {
	s := NewStatusLine()
	s.SetEditMode(true)

	s.HandleKeyPress(tea.KeyPressMsg{Code: tea.KeyBackspace})

	if s.EditBuffer() != "" {
		t.Errorf("expected empty editBuffer, got %q", s.EditBuffer())
	}
}

func TestStatusLine_HandleKeyPress_Enter_ValidName(t *testing.T) {
	s := NewStatusLine()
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
	s := NewStatusLine()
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
	s := NewStatusLine()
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
	s := NewStatusLine()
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
	s := NewStatusLine()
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
			s := NewStatusLine()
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
			s := NewStatusLine()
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
			s := NewStatusLine()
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
			s := NewStatusLine()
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
			"CJK name exceeding 25 runes",
			"这是一个非常非常非常长的中文显示名称超过了限制",
			"...",
		},
		{
			"emoji name exceeding 25 runes",
			"😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀",
			"...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewStatusLine()
			s.SetDisplayName(tt.displayName)
			s.SetConnectionState(StatusConnected)

			result := s.Render(80)

			if !strings.Contains(result, tt.wantSuffix) {
				t.Errorf("expected %q in render output, got %q", tt.wantSuffix, result)
			}

			// Verify the truncated name portion is valid UTF-8.
			parts := strings.SplitN(result, "  ", 2)
			truncatedName := parts[0]
			for _, r := range truncatedName {
				if r == '\uFFFD' {
					t.Errorf("found replacement character U+FFFD in truncated name %q, indicates corrupt multi-byte char", truncatedName)
					break
				}
			}
		})
	}
}

func TestStatusLine_Render_ShortMultiByteNameNotTruncated(t *testing.T) {
	s := NewStatusLine()
	s.SetDisplayName("你好世界")
	s.SetConnectionState(StatusDisconnected)

	result := s.Render(80)
	if !strings.Contains(result, "你好世界") {
		t.Errorf("expected full name in render output, got %q", result)
	}
	// The display name portion (before the first double-space) should not end with "...".
	parts := strings.SplitN(result, "  ", 2)
	if strings.HasSuffix(parts[0], "...") {
		t.Errorf("short multi-byte name should not be truncated, got name part %q", parts[0])
	}
}
