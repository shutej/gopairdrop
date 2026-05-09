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
	if got := len(pd.Devices()); got != 1 {
		t.Errorf("expected 1 device, got %d", got)
	}
}

func TestPairedDevices_Navigation(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
		{DisplayName: "Bob", DeviceName: "PC", RoomSecret: "s2"},
		{DisplayName: "Charlie", DeviceName: "Phone", RoomSecret: "s3"},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)

	// Move down.
	action, _ := pd.HandleMsg(tea.KeyPressMsg{Code: tea.KeyDown})
	if action != nil {
		t.Error("expected no action on navigation")
	}
	if item, ok := pd.selectedDevice(); !ok || item.device.RoomSecret != "s2" {
		t.Errorf("expected selected s2 after down")
	}

	// Move down again.
	pd.HandleMsg(tea.KeyPressMsg{Code: tea.KeyDown})
	if item, ok := pd.selectedDevice(); !ok || item.device.RoomSecret != "s3" {
		t.Errorf("expected selected s3 after second down")
	}

	// Move up.
	pd.HandleMsg(tea.KeyPressMsg{Code: tea.KeyUp})
	if item, ok := pd.selectedDevice(); !ok || item.device.RoomSecret != "s2" {
		t.Errorf("expected selected s2 after up")
	}
}

func TestPairedDevices_ToggleAutoAccept(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1", AutoAccept: false},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)

	action, _ := pd.HandleMsg(tea.KeyPressMsg{Code: 'a'})
	toggle, ok := action.(ActionToggleAutoAccept)
	if !ok {
		t.Fatalf("expected ActionToggleAutoAccept, got %T", action)
	}
	if toggle.RoomSecret != "s1" {
		t.Errorf("expected room secret s1, got %s", toggle.RoomSecret)
	}
	if !toggle.Enabled {
		t.Error("expected enabled=true")
	}

	// Verify the device was updated in place.
	devs := pd.Devices()
	if !devs[0].AutoAccept {
		t.Error("expected AutoAccept to be true after toggle")
	}
}

func TestPairedDevices_Unpair(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)

	action, _ := pd.HandleMsg(tea.KeyPressMsg{Code: 'd'})
	unpair, ok := action.(ActionUnpair)
	if !ok {
		t.Fatalf("expected ActionUnpair, got %T", action)
	}
	if unpair.RoomSecret != "s1" {
		t.Errorf("expected room secret s1, got %s", unpair.RoomSecret)
	}
}

func TestPairedDevices_InitiatePairing(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)

	action, _ := pd.HandleMsg(tea.KeyPressMsg{Code: 'p'})
	if _, ok := action.(ActionInitiatePairing); !ok {
		t.Fatalf("expected ActionInitiatePairing, got %T", action)
	}
}

func TestPairedDevices_Close(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)

	action, _ := pd.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Fatalf("expected ActionClose, got %T", action)
	}
}

func TestPairedDevices_Render_Empty(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)
	view := pd.Render(80, 24)

	if !strings.Contains(view, "No paired devices") {
		t.Error("empty list should show 'No paired devices'")
	}
}

func TestPairedDevices_Render_WithDevices(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "MacBook", AutoAccept: true},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)
	view := pd.Render(80, 24)

	if !strings.Contains(view, "Alice") {
		t.Error("view should contain device name")
	}
	if !strings.Contains(view, "Auto-accept") {
		t.Error("view should show auto-accept indicator")
	}
}

func TestPairedDevices_SetDevices(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)

	pd.SetDevices([]PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
	})

	if got := len(pd.Devices()); got != 1 {
		t.Errorf("expected 1 device after SetDevices, got %d", got)
	}
}

func TestPairedDevices_SetDevices_ClampsSelection(t *testing.T) {
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
		{DisplayName: "Bob", DeviceName: "PC", RoomSecret: "s2"},
		{DisplayName: "Charlie", DeviceName: "Phone", RoomSecret: "s3"},
	}
	pd := NewPairedDevices(DefaultTheme(), devices)

	// Navigate to the last item.
	pd.HandleMsg(tea.KeyPressMsg{Code: tea.KeyDown})
	pd.HandleMsg(tea.KeyPressMsg{Code: tea.KeyDown})

	// Reduce to 1 device -- selection should clamp.
	pd.SetDevices([]PairedDevice{
		{DisplayName: "Alice", DeviceName: "Mac", RoomSecret: "s1"},
	})

	// 'a' on the selected device should return s1.
	action, _ := pd.HandleMsg(tea.KeyPressMsg{Code: 'a'})
	toggle, ok := action.(ActionToggleAutoAccept)
	if !ok {
		t.Fatalf("expected ActionToggleAutoAccept, got %T", action)
	}
	if toggle.RoomSecret != "s1" {
		t.Errorf("expected clamped to s1, got %s", toggle.RoomSecret)
	}
}

func TestPairedDevices_NoActionOnEmptyListActions(t *testing.T) {
	pd := NewPairedDevices(DefaultTheme(), nil)

	// 'a' and 'd' on empty list should return nil.
	action, _ := pd.HandleMsg(tea.KeyPressMsg{Code: 'a'})
	if action != nil {
		t.Errorf("expected nil action for 'a' on empty list, got %T", action)
	}
	action, _ = pd.HandleMsg(tea.KeyPressMsg{Code: 'd'})
	if action != nil {
		t.Errorf("expected nil action for 'd' on empty list, got %T", action)
	}
}

func TestPairedDevices_FilterValue(t *testing.T) {
	item := pairedDeviceItem{device: PairedDevice{
		DisplayName: "Alice",
		DeviceName:  "MacBook",
	}}
	got := item.FilterValue()
	if got != "Alice MacBook" {
		t.Errorf("expected 'Alice MacBook', got %q", got)
	}
}
