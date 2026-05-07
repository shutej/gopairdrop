package tui

// FocusZone represents a focusable region in the TUI.
type FocusZone struct {
	ID     string
	Row    int
	Col    int
	Width  int
	Height int
}

// FocusManager tracks focusable zones and the current focus.
type FocusManager struct {
	zones      []FocusZone
	focusIndex int
}

// NewFocusManager creates a new FocusManager.
func NewFocusManager() *FocusManager {
	return &FocusManager{}
}

// SetZones replaces the current set of focusable zones.
// The focus index is clamped to remain valid.
func (fm *FocusManager) SetZones(zones []FocusZone) {
	fm.zones = zones
	if fm.focusIndex >= len(zones) {
		if len(zones) > 0 {
			fm.focusIndex = len(zones) - 1
		} else {
			fm.focusIndex = 0
		}
	}
}

// Next moves focus to the next zone (wrapping).
func (fm *FocusManager) Next() {
	if len(fm.zones) == 0 {
		return
	}
	fm.focusIndex = (fm.focusIndex + 1) % len(fm.zones)
}

// Prev moves focus to the previous zone (wrapping).
func (fm *FocusManager) Prev() {
	if len(fm.zones) == 0 {
		return
	}
	fm.focusIndex = (fm.focusIndex - 1 + len(fm.zones)) % len(fm.zones)
}

// Current returns the currently focused zone.
// Returns an empty zone if there are no zones.
func (fm *FocusManager) Current() FocusZone {
	if len(fm.zones) == 0 {
		return FocusZone{}
	}
	return fm.zones[fm.focusIndex]
}

// FocusID returns the ID of the currently focused zone.
func (fm *FocusManager) FocusID() string {
	return fm.Current().ID
}

// HandleClick checks if coordinates (x, y) hit any zone.
// If so, it sets focus to that zone and returns true.
func (fm *FocusManager) HandleClick(x, y int) bool {
	for i, z := range fm.zones {
		if x >= z.Col && x < z.Col+z.Width &&
			y >= z.Row && y < z.Row+z.Height {
			fm.focusIndex = i
			return true
		}
	}
	return false
}

// SetFocusByID sets focus to the zone with the given ID.
// Returns true if the zone was found.
func (fm *FocusManager) SetFocusByID(id string) bool {
	for i, z := range fm.zones {
		if z.ID == id {
			fm.focusIndex = i
			return true
		}
	}
	return false
}

// Zones returns the current zones (read-only copy).
func (fm *FocusManager) Zones() []FocusZone {
	out := make([]FocusZone, len(fm.zones))
	copy(out, fm.zones)
	return out
}

// Len returns the number of zones.
func (fm *FocusManager) Len() int {
	return len(fm.zones)
}

// Index returns the current focus index.
func (fm *FocusManager) Index() int {
	return fm.focusIndex
}
