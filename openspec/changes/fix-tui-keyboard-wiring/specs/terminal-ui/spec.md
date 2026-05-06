## ADDED Requirements

### Requirement: Quit Key
The TUI MUST exit the program when the user presses `q` or `ctrl+c`.

#### Scenario: Quit with q key
- **WHEN** the TUI is running and the user presses `q`
- **THEN** the Bubbletea program exits cleanly

#### Scenario: Quit with ctrl+c
- **WHEN** the TUI is running and the user presses `ctrl+c`
- **THEN** the Bubbletea program exits cleanly

### Requirement: Key Event Delegation to Sub-Widgets
The TUI MUST route keyboard events to active sub-widgets (`PublicRoom`, `roomPopover`) before handling global keys in the main `App`.

#### Scenario: Keys delegate to public room when in public room state
- **WHEN** the TUI is in `StatePublicRoom` and `publicRoom` is not nil
- **THEN** key press events are forwarded to `publicRoom.Update(msg)`
- **AND** the returned model is assigned back to `a.publicRoom`

#### Scenario: Keys delegate to room popover when visible
- **WHEN** `popoverVisible` is true and `roomPopover` is not nil
- **THEN** key press events are forwarded to `roomPopover.Update(msg)`
- **AND** the returned model is assigned back to `a.roomPopover`

#### Scenario: Global keys handled when no sub-widget is active
- **WHEN** no sub-widget is active (not in public room, popover not visible)
- **THEN** key press events are handled by `App.handleKey(msg)` for global navigation

### Requirement: Room Popover Keyboard Trigger
The TUI MUST allow the user to open the room popover via keyboard.

#### Scenario: Open popover with j key
- **WHEN** the user presses `j` and the room popover is not already visible
- **THEN** the TUI calls `showRoomPopover()` to display the popover overlay
- **AND** the `popoverVisible` flag is set to true

### Requirement: Popover Escape Closes Overlay
The TUI MUST allow the user to close the room popover via Escape.

#### Scenario: Escape closes popover, stays in room
- **WHEN** the room popover is visible and the user presses `Escape`
- **THEN** the TUI calls `hideRoomPopover()` to dismiss the overlay
- **AND** the client remains in the current public room (if any)

## MODIFIED Requirements

### Requirement: Peer List View
The TUI's peer list view keyboard handling MUST include a working quit action.

#### Scenario: Navigate peers with arrow keys
- **WHEN** the user presses `up` or `down` in the peer list
- **THEN** the selected peer index changes accordingly
- **AND** wrap-around is supported (first to last, last to first)

#### Scenario: Select peer with Enter
- **WHEN** the user presses `Enter` on a selected peer in the peer list
- **THEN** the TUI logs a message indicating the selected peer
- **AND** enters the peer action state for further interaction

#### Scenario: Cancel with Escape
- **WHEN** the user presses `Escape` from any non-peer-list state
- **THEN** the TUI returns to the peer list state
