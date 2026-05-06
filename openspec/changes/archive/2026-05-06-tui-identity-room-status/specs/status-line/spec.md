## ADDED Requirements

### Requirement: Display Name Capture
The TUI MUST capture and store the `displayName` and `deviceName` sent by the PairDrop server in the `display-name` WebSocket message upon connection.

#### Scenario: Capture display name on connect
- **WHEN** the client receives a `display-name` message from the server
- **THEN** the TUI stores the `displayName` and `deviceName` in its status line state

#### Scenario: Update display name on change
- **WHEN** the client receives a `display-name-changed` message from the server
- **THEN** the TUI updates the stored display name in the status line

### Requirement: Status Line Rendering
The TUI MUST render a single-line status bar above the peer list containing the display name, connection status, and discovery state.

#### Scenario: Status line when connected to IP room
- **WHEN** the client is connected and has joined the IP room
- **THEN** the status line renders as: `{displayName} ● Visible on this network ● [JOIN...]`
- **AND** the display name is left-aligned, connection status is centered, and the room action is right-aligned

#### Scenario: Status line when in a public room
- **WHEN** the client is connected and joined a public room with code `ABCDE`
- **THEN** the status line renders as: `{displayName} ● Visible on this network ● Visible in room ABCDE`

#### Scenario: Status line when disconnected
- **WHEN** the client is disconnected
- **THEN** the status line renders as: `{displayName} ● Disconnected`

#### Scenario: Status line truncation
- **WHEN** the display name exceeds the available terminal width
- **THEN** the display name is truncated with ellipsis (`...`) to fit the status line

### Requirement: Display Name Editing
The TUI MUST allow the user to edit their display name by clicking (or pressing Enter on) the display name region of the status line.

#### Scenario: Enter display name edit mode
- **WHEN** the user presses Enter while the display name region is focused in the status line
- **THEN** the TUI enters inline edit mode, replacing the display name with a text input cursor

#### Scenario: Confirm display name edit
- **WHEN** the user presses Enter with a valid non-empty display name
- **THEN** the TUI sends a `display-name-changed` message to the server
- **AND** updates the displayed name to the new value
- **AND** exits edit mode

#### Scenario: Reject empty display name
- **WHEN** the user presses Enter with an empty display name
- **THEN** the TUI rejects the edit, shows an error message in the message log
- **AND** exits edit mode without sending a server message

#### Scenario: Cancel display name edit
- **WHEN** the user presses Escape while in display name edit mode
- **THEN** the TUI discards any changes and exits edit mode
- **AND** reverts to the previously displayed display name

### Requirement: Discovery State Tracking
The TUI MUST track and display the current discovery state based on which rooms the client has joined.

#### Scenario: Discovery state is IP room when only in IP room
- **WHEN** the client has joined the IP room but no public room
- **THEN** the discovery state displays as "Visible on this network"

#### Scenario: Discovery state is public room when in a public room
- **WHEN** the client has joined a public room
- **THEN** the discovery state displays as "Visible in room {code}" where `{code}` is the 5-character room code in uppercase

#### Scenario: Discovery state when disconnected
- **WHEN** the client is disconnected
- **THEN** the discovery state is not displayed (replaced by connection status)

### Requirement: Connection Status Display
The TUI MUST display the current connection status in the status line.

#### Scenario: Connected status
- **WHEN** the WebSocket connection is established
- **THEN** the status line displays "● Visible" (filled circle)

#### Scenario: Connecting status
- **WHEN** the WebSocket connection is being established
- **THEN** the status line displays "○ Connecting..." (open circle)

#### Scenario: Disconnected status
- **WHEN** the WebSocket connection is closed
- **THEN** the status line displays "○ Disconnected" (open circle)

## MODIFIED Requirements

### Requirement: Peer List View Layout
The TUI's peer list view MUST replace the bare connection status indicator with the new status line component above the peer list box.

#### Scenario: Peer list shows status line above peers
- **WHEN** the TUI is in the peer list state
- **THEN** the status line is rendered as the first line above the "┌ Discovered Peers ────┐" box
- **AND** the footer text "gopairdrop — Terminal UI for PairDrop" remains at the bottom
