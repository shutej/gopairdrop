## ADDED Requirements

### Requirement: Peer List View
The TUI MUST display discovered peers in a scrollable list with their display names and device names.

#### Scenario: Show discovered peers
- **WHEN** peers are discovered via the IP room
- **THEN** the TUI renders a viewport showing each peer's `displayName`, `deviceName`, and `rtcSupported` status
- **AND** the list updates in real-time as peers join or leave

#### Scenario: Select a peer
- **WHEN** the user navigates to a peer in the list and confirms selection
- **THEN** the TUI enters a peer action state (send file, pair, or join public room)

### Requirement: Pairing Code Display
The TUI MUST display a pairing QR code and numeric code for device pairing.

#### Scenario: Display pairing QR code
- **WHEN** the user initiates device pairing
- **THEN** the TUI renders a QR code in a viewport showing the 6-digit `pairKey`
- **AND** the QR code is rendered as ANSI color blocks suitable for phone camera scanning

#### Scenario: Display pairing code text
- **WHEN** the QR code is displayed
- **THEN** the TUI also shows the 6-digit numeric `pairKey` as text below the QR code

#### Scenario: Cancel pairing
- **WHEN** the user cancels the pairing flow
- **THEN** the TUI sends a `pair-device-cancel` message and returns to the peer list

### Requirement: Public Room View
The TUI MUST allow users to create and join public rooms.

#### Scenario: Create public room
- **WHEN** the user selects "create public room"
- **THEN** the TUI sends a `create-public-room` message
- **AND** displays the 5-character `roomId` as a QR code and text

#### Scenario: Join public room
- **WHEN** the user enters a 5-character room code
- **THEN** the TUI sends a `join-public-room` message
- **AND** if invalid, shows an error message

### Requirement: File Transfer Progress View
The TUI MUST display file transfer progress with file name, size, and percentage.

#### Scenario: Show outgoing transfer progress
- **WHEN** the user sends files to a peer
- **THEN** the TUI displays a progress view with file name, total size, bytes sent, and percentage complete
- **AND** shows a spinner animation while transferring

#### Scenario: Show incoming transfer progress
- **WHEN** the user receives files from a peer
- **THEN** the TUI displays a progress view and prompts the user to accept or reject

#### Scenario: Transfer complete
- **WHEN** a file transfer completes
- **THEN** the TUI shows a success message and returns to the peer list

### Requirement: Window Resize Handling
The TUI MUST handle terminal window resize events gracefully.

#### Scenario: Resize viewport
- **WHEN** the terminal window is resized
- **THEN** the TUI redistributes available height among the message list, loader, input editor, and footer components
- **AND** all rendered text fits within the new dimensions without truncation

## MODIFIED Requirements

### Requirement: Peer List View Layout
The TUI's peer list view MUST replace the bare connection status indicator with the new status line component above the peer list box.

#### Scenario: Peer list shows status line above peers
- **WHEN** the TUI is in the peer list state
- **THEN** the status line is rendered as the first line above the "┌ Discovered Peers ────┐" box
- **AND** the footer text "gopairdrop — Terminal UI for PairDrop" remains at the bottom
