package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestPairedDevices_New(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "MacBook", RoomSecret: "s1"},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)
	if len(pd.devices) != 1 {
		t.Errorf("expected 1 device, got %d", len(pd.devices))
	}
}

func TestPairedDevices_Navigation(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
		{DisplayName: "Bob", DeviceName: "PC", RoomSecret: "s2"},
		{DisplayName: "Charlie", DeviceName: "Phone", RoomSecret: "s3"},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)

	pd, _ = pd.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	if pd.selected != 1 {
		t.Errorf("expected selected 1, got %d", pd.selected)
	}

	pd, _ = pd.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	if pd.selected != 2 {
		t.Errorf("expected selected 2, got %d", pd.selected)
	}

	pd, _ = pd.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	if pd.selected != 2 {
		t.Errorf("expected selected 2 (no wrap), got %d", pd.selected)
	}

	pd, _ = pd.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})
	if pd.selected != 1 {
		t.Errorf("expected selected 1, got %d", pd.selected)
	}
}

func TestPairedDevices_ToggleAutoAccept(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1", AutoAccept: false},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)

	toggled := false
	pd.OnToggleAutoAccept = func(secret string, enabled bool) {
		toggled = true
		if secret != "s1" {
			t.Errorf("expected s1, got %s", secret)
		}
		if !enabled {
			t.Error("expected enabled=true")
		}
	}

	pd, _ = pd.handleKey(tea.KeyPressMsg{Code: 'a'})
	if !toggled {
		t.Error("expected OnToggleAutoAccept to be called")
	}
	if !pd.devices[0].AutoAccept {
		t.Error("expected AutoAccept to be true")
	}
}

func TestPairedDevices_Unpair(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)

	unpaired := false
	pd.OnUnpair = func(secret string) {
		unpaired = true
		if secret != "s1" {
			t.Errorf("expected s1, got %s", secret)
		}
	}

	pd, _ = pd.handleKey(tea.KeyPressMsg{Code: 'd'})
	if !unpaired {
		t.Error("expected OnUnpair to be called")
	}
}

func TestPairedDevices_Close(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)
	closed := false
	pd.OnClose = func() { closed = true }

	pd, _ = pd.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !closed {
		t.Error("expected OnClose on esc")
	}
}

func TestPairedDevices_View_Empty(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)
	view := pd.View()

	if !strings.Contains(view, "No paired devices") {
		t.Error("empty list should show 'No paired devices'")
	}
}

func TestPairedDevices_View_WithDevices(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "MacBook", AutoAccept: true},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)
	view := pd.View()

	if !strings.Contains(view, "Alice") {
		t.Error("view should contain device name")
	}
	if !strings.Contains(view, "Auto-accept") {
		t.Error("view should show auto-accept indicator")
	}
}

func TestPairedDevices_SetDevices(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)
	pd.selected = 5

	pd.SetDevices([]PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
	})

	if pd.selected != 0 {
		t.Errorf("expected selected clamped to 0, got %d", pd.selected)
	}
}
