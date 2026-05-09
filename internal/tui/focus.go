package tui

// FocusState represents which top-level area currently has focus.
// Dialogs manage their own internal focus (button selection, input fields);
// the app only needs to know which top-level area is active.
type FocusState int

const (
	FocusNone     FocusState = iota
	FocusPeerList            // Peer list navigation
	FocusDialog              // Active dialog owns focus (transfer request, text send, etc.)
)

// MouseClickable is implemented by components that handle mouse clicks.
// The main app translates global mouse coordinates to component-relative
// coordinates and delegates to the appropriate component based on layout
// regions. Components return an Action if the click was consumed, nil otherwise.
type MouseClickable interface {
	HandleMouseClick(x, y int) Action
}
