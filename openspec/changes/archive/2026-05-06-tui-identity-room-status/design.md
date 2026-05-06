## Context

The TUI currently renders a bare connection status (`● Connected`) above the peer list. The PairDrop web UI shows identity and discovery state prominently:

```
You are known as: Lavender Wildcat
You can be discovered: on this network  in room JTVUH
```

The `PublicRoom` component (`internal/tui/publicroom.go`) already exists (~470 lines) with full QR generation, 5-char input boxes, and CLOSE/LEAVE/JOIN buttons — but it takes over the entire screen via `SetPublicRoomMode()`. The PairDrop web UI uses a dialog/overlay pattern instead.

The `DisplayName` type exists in the protocol client (`internal/pairdrop/types.go:75-81`) but the TUI never consumes it.

## Goals / Non-Goals

**Goals:**
- Display self-identity (displayName + deviceName) in the status line
- Show discovery state (IP room = "on this network", public room = "in room ABCDE")
- Allow inline editing of display name by clicking it
- Reuse `PublicRoom` component in a popover overlay triggered from the status line
- `[JOIN...]` auto-creates a room (same as PairDrop web `create-public-room`)
- Room state transitions: CLOSE stays in room, LEAVE exits room, new code joins new room
- Clicking "Visible in room ABCDE" reopens the popover

**Non-Goals:**
- Secret/paired device display and management (deferred)
- Display name persistence across sessions (deferred)
- Full-screen public room takeover (existing `SetPublicRoomMode()` path remains but is not the primary path)
- QR code scanner integration

## Decisions

### 1. Single-line status line with clickable regions
**Decision**: The status line is a single line with three regions:
```
Lavender Wildcat ● Visible on this network ● [JOIN...]
^editable^            ^status^            ^room action^
```
**Rationale**: Matches the user's specification. Keeps the peer list maximized. The `●` separators provide clear visual distinction between regions.

**Alternatives considered**:
- Multi-line status header: Adds vertical space, reduces peer list area
- Footer-only status: Pairs with existing footer but less prominent

### 2. Status line state tracking
**Decision**: Add a new `StatusLineState` struct to `App`:
```go
type StatusLineState struct {
    DisplayName    string
    DeviceName     string
    Connection     ConnectionStatus
    Discovery      DiscoveryState
    PublicRoomCode string  // empty when not in a public room
    EditMode       bool    // display name is being edited
}

type DiscoveryState int
const (
    DiscoveryIP DiscoveryState = iota
    DiscoveryPublicRoom
    DiscoveryNone
)
```
**Rationale**: Centralizes all status line data in one struct. `DiscoveryState` cleanly distinguishes between IP room and public room visibility.

### 3. PublicRoom component reused in popover
**Decision**: Do not modify `PublicRoom`. Instead, create a `RoomPopover` wrapper that:
- Contains a `*PublicRoom` instance
- Renders it in a constrained-width overlay (not full-screen)
- Handles the popover lifecycle (show/hide) and keyboard events
- Passes through `OnClose`, `OnLeave`, `OnJoin` callbacks to the `App`

**Rationale**: `PublicRoom` is ~470 lines and fully tested. Reusing it avoids duplication and ensures the popover behaves identically to the existing full-screen flow. The wrapper handles the different rendering context.

### 4. Popover overlay rendering approach
**Decision**: Use Bubbletea V2's view composition to render the popover as an overlay on top of the peer list, using lipgloss borders and centered positioning. The overlay has a fixed max width (e.g., 50 chars) and is vertically centered.

**Rationale**: Bubbletea V2 supports nested views. The popover is just another view state — not a full `tea.Model` transition. This keeps the peer list visible underneath and matches the PairDrop web dialog pattern.

**Alternatives considered**:
- Modal `tea.Model` stack: More complex, loses context of the underlying view
- Replace content area: Would require state machine changes, loses peer list visibility

### 5. JOIN... auto-creates room
**Decision**: Clicking `[JOIN...]` sends `create-public-room` to the server immediately. The generated room code is shown in the popover. Entering a code in the input boxes sends `join-public-room` with `createIfInvalid: true` (matching PairDrop web behavior).

**Rationale**: Matches PairDrop web UI exactly. The web UI's `join-public-room` with `createIfInvalid: true` is the same code path as `create-public-room` when the room doesn't exist.

### 6. Display name editing is session-only
**Decision**: The edited display name is sent to the server via `display-name-changed` but not persisted. On reconnect, the server assigns a new auto-generated name.

**Rationale**: The PairDrop web UI persists custom names in `localStorage`, but the Go client has no local storage mechanism. This is a natural deferred improvement.

## Risks / Trade-offs

| Risk | Mitigation |
|------|-----------|
| `PublicRoom` component is tightly coupled to full-screen rendering | The wrapper controls width/height via `SetWidth`/`SetHeight` on the component. The component already handles window resize via `tea.WindowSizeMsg`. |
| Inline display name editing competes with peer list navigation | When in edit mode, `up`/`down`/`enter`/`esc` are intercepted by the input. The `showInput` flag already exists on `App` for this purpose. |
| Status line text may overflow on narrow terminals | Truncate display name with ellipsis if it exceeds available width. Discovery state text is fixed-width. |
| Room state must sync between TUI and client | All room state changes go through the client's existing event channels (`PublicRoomCreated`, `PublicRoomLeft`, `PublicRoomIDInvalid`). The TUI reacts to these events. |

## Migration Plan

No migration needed — this is additive to the existing TUI. The existing `SetPublicRoomMode()` full-screen path remains functional but is superseded by the popover overlay as the primary interaction path.

## Open Questions

1. **Max display name length**: The server likely has a limit. What is it? (PairDrop web appears to allow ~30 chars)
2. **Display name validation rules**: What constitutes an "invalid" name? Empty? Too long? Special characters?
3. **Popover vertical positioning**: Centered in the remaining viewport height (after status line and peer list header)? Or anchored to the status line position?
