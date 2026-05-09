package tui

import "testing"

func TestFocusState_Constants(t *testing.T) {
	// Ensure the enum values are distinct.
	states := []FocusState{FocusNone, FocusPeerList, FocusDialog}
	seen := make(map[FocusState]bool)
	for _, s := range states {
		if seen[s] {
			t.Errorf("duplicate FocusState value: %d", s)
		}
		seen[s] = true
	}
}

func TestFocusState_Ordering(t *testing.T) {
	// FocusNone should be the zero value (iota starts at 0).
	if FocusNone != 0 {
		t.Errorf("FocusNone = %d, want 0", FocusNone)
	}
	// Each subsequent value should be greater.
	if FocusPeerList <= FocusNone {
		t.Error("expected FocusPeerList > FocusNone")
	}
	if FocusDialog <= FocusPeerList {
		t.Error("expected FocusDialog > FocusPeerList")
	}
}
