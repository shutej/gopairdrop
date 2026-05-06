## ADDED Requirements

### Requirement: Popover Overlay Trigger
The TUI MUST provide a `[JOIN...]` button in the status line that triggers a popover overlay for public room management.

#### Scenario: JOIN... button visible when not in public room
- **WHEN** the client is not in a public room
- **THEN** the status line displays `[JOIN...]` as a clickable button in the right region

#### Scenario: JOIN... button triggers popover
- **WHEN** the user clicks (or presses Enter on) the `[JOIN...]` button
- **THEN** the TUI opens a popover overlay centered on the screen
- **AND** the popover contains the `PublicRoom` component in join mode (no QR, 5-char input boxes, hint text, and CLOSE/LEAVE/JOIN buttons)

#### Scenario: Room code button visible when in public room
- **WHEN** the client is in a public room with code `ABCDE`
- **THEN** the status line displays `Visible in room ABCDE` as a clickable element in the right region
- **AND** clicking it opens the same popover overlay

### Requirement: Popover Overlay Layout
The TUI MUST render the popover overlay as a bordered box centered on the viewport, with the peer list visible behind it.

#### Scenario: Popover dimensions
- **WHEN** the popover overlay is displayed
- **THEN** it has a maximum width of 50 characters
- **AND** it is vertically centered in the remaining viewport area (below the status line)
- **AND** it has a rounded border using lipgloss styling consistent with existing TUI components

#### Scenario: Popover contains PublicRoom component
- **WHEN** the popover overlay is displayed
- **THEN** it renders the `PublicRoom` component which shows:
  - QR code and room code (when in a room)
  - "OR" divider
  - 5-character input boxes
  - Hint text
  - Button row (CLOSE / LEAVE / JOIN)

### Requirement: Auto-Create Room on JOIN...
The TUI MUST auto-create a public room when the user triggers `[JOIN...]` without having an existing room.

#### Scenario: Create room on JOIN... click
- **WHEN** the user clicks `[JOIN...]` and is not currently in a public room
- **THEN** the TUI sends a `create-public-room` message to the server
- **AND** upon receiving `public-room-created`, the popover shows the generated QR code, room code, and CLOSE/LEAVE buttons
- **AND** the status line updates to show `Visible in room {code}`

### Requirement: Popover CLOSE Behavior
The TUI MUST keep the client in the current public room when the popover is dismissed via CLOSE.

#### Scenario: CLOSE dismisses overlay only
- **WHEN** the user presses Enter on the CLOSE button in the popover
- **THEN** the TUI dismisses the popover overlay
- **AND** the client remains joined to the current public room
- **AND** the status line continues to show `Visible in room {code}`

### Requirement: Popover LEAVE Behavior
The TUI MUST leave the current public room and revert the status line when the user presses LEAVE in the popover.

#### Scenario: LEAVE exits room and reverts status line
- **WHEN** the user presses Enter on the LEAVE button in the popover
- **THEN** the TUI sends a `leave-public-room` message to the server
- **AND** upon receiving `public-room-left`, dismisses the popover
- **AND** reverts the status line right region to `[JOIN...]`
- **AND** clears the stored public room code

### Requirement: Popover New Code Join Behavior
The TUI MUST leave the current room and join a new room when the user types a new 5-character code and presses JOIN in the popover.

#### Scenario: Enter new code and JOIN
- **WHEN** the user types a 5-character code in the input boxes and presses Enter on JOIN
- **THEN** the TUI sends a `join-public-room` message with `createIfInvalid: true`
- **AND** upon receiving `public-room-left` (if previously in a room), leaves the old room
- **AND** upon receiving `public-room-created` or `public-room-id-invalid`, updates accordingly
- **AND** if the room is created or joined successfully, shows the QR code and updates the status line

#### Scenario: Invalid room code
- **WHEN** the user enters a 5-character code that does not exist and presses JOIN
- **THEN** the server creates a new room with that code (due to `createIfInvalid: true`)
- **AND** the popover shows the new room's QR code and code

### Requirement: Popover Keyboard Navigation
The TUI MUST support full keyboard navigation within the popover overlay.

#### Scenario: Tab navigates between buttons
- **WHEN** the popover overlay is focused
- **THEN** Tab cycles focus through CLOSE → LEAVE → JOIN buttons
- **AND** Shift+Tab cycles in reverse

#### Scenario: Enter activates focused button
- **WHEN** a button is focused in the popover
- **THEN** pressing Enter activates that button (CLOSE, LEAVE, or JOIN)

#### Scenario: Escape dismisses popover
- **WHEN** the popover overlay is open
- **THEN** pressing Escape sends the same action as CLOSE (dismisses overlay, stays in room)

#### Scenario: Character input advances through boxes
- **WHEN** the user types a character while the popover input is focused
- **THEN** the character fills the current input box and focus advances to the next box
- **AND** when all 5 boxes are filled, the JOIN button becomes enabled
