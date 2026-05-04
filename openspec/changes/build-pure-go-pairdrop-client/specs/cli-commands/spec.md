## ADDED Requirements

### Requirement: Send Command
The client MUST support sending files to peers via the `--send` CLI subcommand.

#### Scenario: Send file to peer by name
- **WHEN** the user runs `gopairdrop --send --peer "MacBook" file.pdf`
- **THEN** the client discovers the peer named "MacBook" on the local network
- **AND** initiates a file transfer of `file.pdf` to that peer
- **AND** displays transfer progress until completion or failure

#### Scenario: Send multiple files
- **WHEN** the user runs `gopairdrop --send --peer "MacBook" file1.txt file2.pdf`
- **THEN** the client sends all specified files sequentially to the peer

#### Scenario: Send file when no peers found
- **WHEN** the user runs `gopairdrop --send --peer "MacBook" file.pdf`
- **AND** no peers are discovered on the network
- **THEN** the client exits with an error message indicating no peers were found

#### Scenario: Send file to peer by public room
- **WHEN** the user runs `gopairdrop --send --room abc12 file.pdf`
- **THEN** the client joins public room "abc12" and sends the file to the first available peer
- **AND** leaves the room after the transfer completes

### Requirement: Pair Command
The client MUST support displaying a pairing code via the `--pair` CLI subcommand.

#### Scenario: Display pairing code
- **WHEN** the user runs `gopairdrop --pair`
- **THEN** the client initiates device pairing and displays the 6-digit `pairKey`
- **AND** shows the pairing QR code in the terminal
- **AND** waits for the other device to join the pairing

#### Scenario: Pairing timeout
- **WHEN** the pairing code is displayed for more than 60 seconds without the other device joining
- **THEN** the client cancels the pairing and exits with a timeout message

### Requirement: Join Command
The client MUST support joining a public room via the `--join` CLI subcommand.

#### Scenario: Join public room
- **WHEN** the user runs `gopairdrop --join abc12`
- **THEN** the client joins public room "abc12"
- **AND** displays the peers in the room
- **AND** exits after 30 seconds with no peer activity

#### Scenario: Join invalid room
- **WHEN** the user runs `gopairdrop --join invalid`
- **AND** the room code does not exist
- **THEN** the client displays an error message and exits

### Requirement: Default TUI Mode
When invoked without subcommands, the client MUST launch the Bubbletea V2 terminal UI.

#### Scenario: Launch TUI
- **WHEN** the user runs `gopairdrop` with no arguments
- **THEN** the client connects to pairdrop.net and launches the interactive TUI
- **AND** displays the peer list, footer, and input editor

#### Scenario: Quit TUI
- **WHEN** the user presses Ctrl+C in the TUI
- **THEN** the client disconnects from the server and exits cleanly
