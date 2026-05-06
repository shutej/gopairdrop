## ADDED Requirements

### Requirement: Popover Overlay Keyboard Trigger
The TUI MUST allow the user to open the public room popover overlay via the `j` key.

#### Scenario: Open popover from peer list
- **WHEN** the TUI is in the peer list state and the user presses `j`
- **THEN** the room popover overlay is displayed
- **AND** the `PublicRoom` component inside the popover is in join mode (no QR code, input boxes visible)

#### Scenario: Open popover when already in a room
- **WHEN** the TUI is in a public room and the user presses `j`
- **THEN** the room popover overlay is displayed
- **AND** the `PublicRoom` component shows the QR code and room code

#### Scenario: Close popover with Escape
- **WHEN** the room popover overlay is visible and the user presses `Escape`
- **THEN** the overlay is dismissed
- **AND** the client remains in the current public room (if any)
- **AND** the status line continues to show the room code

### Requirement: Popover Character Input Navigation
The TUI MUST advance focus through the 5 character input boxes as the user types, and enable the JOIN button when all boxes are filled.

#### Scenario: Type character advances focus
- **WHEN** the user types a character while an input box is focused
- **THEN** the character fills the current box and focus advances to the next box
- **AND** when all 5 boxes are filled, the JOIN button becomes enabled

#### Scenario: Backspace moves focus backward
- **WHEN** the user presses Backspace while an input box (other than the first) is focused
- **THEN** focus moves to the previous input box
- **AND** the current box is not modified
