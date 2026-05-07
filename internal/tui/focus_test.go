package tui

import "testing"

func TestFocusManager_NewEmpty(t *testing.T) {
	fm := NewFocusManager()
	if fm.Len() != 0 {
		t.Errorf("expected 0 zones, got %d", fm.Len())
	}
	if fm.FocusID() != "" {
		t.Errorf("expected empty focus ID, got %q", fm.FocusID())
	}
}

func TestFocusManager_SetZones(t *testing.T) {
	fm := NewFocusManager()
	zones := []FocusZone{
		{ID: "a", Row: 0, Col: 0, Width: 10, Height: 1},
		{ID: "b", Row: 1, Col: 0, Width: 10, Height: 1},
		{ID: "c", Row: 2, Col: 0, Width: 10, Height: 1},
	}
	fm.SetZones(zones)

	if fm.Len() != 3 {
		t.Errorf("expected 3 zones, got %d", fm.Len())
	}
	if fm.FocusID() != "a" {
		t.Errorf("expected focus on 'a', got %q", fm.FocusID())
	}
}

func TestFocusManager_NextPrev(t *testing.T) {
	fm := NewFocusManager()
	fm.SetZones([]FocusZone{
		{ID: "a"}, {ID: "b"}, {ID: "c"},
	})

	fm.Next()
	if fm.FocusID() != "b" {
		t.Errorf("expected 'b', got %q", fm.FocusID())
	}

	fm.Next()
	if fm.FocusID() != "c" {
		t.Errorf("expected 'c', got %q", fm.FocusID())
	}

	fm.Next()
	if fm.FocusID() != "a" {
		t.Errorf("expected 'a' (wrap), got %q", fm.FocusID())
	}

	fm.Prev()
	if fm.FocusID() != "c" {
		t.Errorf("expected 'c' (prev wrap), got %q", fm.FocusID())
	}

	fm.Prev()
	if fm.FocusID() != "b" {
		t.Errorf("expected 'b', got %q", fm.FocusID())
	}
}

func TestFocusManager_NextPrev_Empty(t *testing.T) {
	fm := NewFocusManager()
	fm.Next() // should not panic
	fm.Prev() // should not panic
	if fm.FocusID() != "" {
		t.Errorf("expected empty, got %q", fm.FocusID())
	}
}

func TestFocusManager_HandleClick(t *testing.T) {
	fm := NewFocusManager()
	fm.SetZones([]FocusZone{
		{ID: "top", Row: 0, Col: 0, Width: 20, Height: 1},
		{ID: "mid", Row: 2, Col: 5, Width: 10, Height: 3},
		{ID: "bot", Row: 6, Col: 0, Width: 20, Height: 1},
	})

	tests := []struct {
		name    string
		x, y    int
		wantHit bool
		wantID  string
	}{
		{"click top", 5, 0, true, "top"},
		{"click mid", 10, 3, true, "mid"},
		{"click bot", 15, 6, true, "bot"},
		{"miss", 50, 50, false, "bot"}, // stays on previous
		{"edge of mid", 5, 2, true, "mid"},
		{"just outside mid", 4, 2, false, "mid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hit := fm.HandleClick(tt.x, tt.y)
			if hit != tt.wantHit {
				t.Errorf("HandleClick(%d,%d) hit=%v, want %v", tt.x, tt.y, hit, tt.wantHit)
			}
			if fm.FocusID() != tt.wantID {
				t.Errorf("after click focus=%q, want %q", fm.FocusID(), tt.wantID)
			}
		})
	}
}

func TestFocusManager_SetFocusByID(t *testing.T) {
	fm := NewFocusManager()
	fm.SetZones([]FocusZone{
		{ID: "a"}, {ID: "b"}, {ID: "c"},
	})

	if !fm.SetFocusByID("c") {
		t.Error("expected SetFocusByID to return true for existing ID")
	}
	if fm.FocusID() != "c" {
		t.Errorf("expected 'c', got %q", fm.FocusID())
	}

	if fm.SetFocusByID("nonexistent") {
		t.Error("expected SetFocusByID to return false for missing ID")
	}
	if fm.FocusID() != "c" {
		t.Errorf("focus should remain 'c', got %q", fm.FocusID())
	}
}

func TestFocusManager_SetZones_ClampsFocus(t *testing.T) {
	fm := NewFocusManager()
	fm.SetZones([]FocusZone{{ID: "a"}, {ID: "b"}, {ID: "c"}})
	fm.SetFocusByID("c") // index 2

	// Shrink zones - focus should clamp
	fm.SetZones([]FocusZone{{ID: "x"}, {ID: "y"}})
	if fm.Index() != 1 {
		t.Errorf("expected focus index 1 (clamped), got %d", fm.Index())
	}
}

func TestFocusManager_Zones_ReturnsCopy(t *testing.T) {
	fm := NewFocusManager()
	fm.SetZones([]FocusZone{{ID: "a"}, {ID: "b"}})

	zones := fm.Zones()
	zones[0].ID = "modified"

	if fm.Zones()[0].ID != "a" {
		t.Error("Zones() should return a copy, not a reference")
	}
}
