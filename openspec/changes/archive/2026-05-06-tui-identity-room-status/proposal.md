## Why

The current TUI shows only a connection status indicator with no identity or room awareness, making it impossible for users to know how they appear to peers or manage public room sessions — a core PairDrop discovery pattern.

## What Changes

- **Status line**: Replace the bare `● Connected` text with a single-line status showing display name, connection status, and discovery state (e.g., `Lavender Wildcat ● Visible on this network ● [JOIN...]` or `Lavender Wildcat ● Visible on this network ● Visible in room JTVUH`)
- **Display name capture**: Store and display the `displayName`/`deviceName` sent by the server on connect
- **Editable display name**: Clicking the display name opens an inline edit mode; invalid names are rejected
- **Public room popover overlay**: Reuse the existing `PublicRoom` component in a popover overlay triggered from the status line (not full-screen takeover)
- **JOIN... auto-create**: Clicking `[JOIN...]` creates a new public room immediately and shows the popover with the generated code and QR
- **Room state transitions**: Entering a new code in the popover leaves the current room and joins the new one; `[CLOSE]` dismisses the popover while staying in the room; `[LEAVE]` leaves the room and reverts the status line to `[JOIN...]`
- **Deferred**: Secret/paired device display and management

## Capabilities

### New Capabilities
- `status-line`: Display name capture, edit, and display; connection status; discovery state indicator
- `public-room-overlay`: Popover overlay for public room management (create, join, close, leave) triggered from the status line

### Modified Capabilities
- `terminal-ui`: MODIFIED — the peer list view's status line and footer area are replaced with the new status line component; the `PublicRoom` component is reused in a popover context rather than full-screen mode

## Impact

- `internal/tui/app.go` — App model, state management, View rendering, status line methods
- `internal/tui/types.go` — new types for status line state, discovery state
- `internal/tui/publicroom.go` — reuse in popover context (no changes to the component itself, but new wrapper/consumer)
- `internal/tui/button.go` — existing reusable buttons used in status line
- `internal/pairdrop/client.go` — must wire `DisplayName` events to TUI to capture identity
- `internal/pairdrop/types.go` — existing `DisplayName` type already exists
- `cmd/gopairdrop/main.go` — wiring of display name events from client to TUI
