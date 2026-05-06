## 1. Types and State

- [x] 1.1 Add `StatusLineState` struct to `internal/tui/types.go` with `DisplayName`, `DeviceName`, `Connection`, `Discovery`, `PublicRoomCode`, `EditMode` fields
- [x] 1.2 Add `DiscoveryState` type with `DiscoveryIP`, `DiscoveryPublicRoom`, `DiscoveryNone` constants to `internal/tui/types.go`
- [x] 1.3 Add `selfDisplayName` and `selfDeviceName` fields to `App` struct in `internal/tui/app.go`
- [x] 1.4 Add `statusLine` field of type `StatusLineState` to `App` struct
- [x] 1.5 Add `popoverVisible` bool field to `App` struct for popover overlay state
- [x] 1.6 Add `roomPopover` field of type `*PublicRoom` to `App` struct for the popover instance

## 2. Display Name Capture

- [x] 2.1 Wire `DisplayName` event channel from `pairdrop.Client` to `App` in `cmd/gopairdrop/main.go`
- [x] 2.2 Add `DisplayNameMsg` message type to `internal/tui/types.go` for bubbletea message passing
- [x] 2.3 Handle `DisplayNameMsg` in `App.Update()` to store `displayName` and `deviceName` in `statusLine`
- [x] 2.4 Handle `DisplayNameChangedMsg` in `App.Update()` to update the stored display name

## 3. Status Line Rendering

- [x] 3.1 Create `viewStatusLine()` method on `App` that renders the single-line status bar
- [x] 3.2 Implement discovery state text: "Visible on this network" for IP room, "Visible in room ABCDE" for public room
- [x] 3.3 Implement connection status symbol: filled circle for connected, open circle for disconnected/connecting
- [x] 3.4 Implement `[JOIN...]` button rendering when not in a public room (using existing `Button`/`Buttons` from `button.go`)
- [x] 3.5 Implement room code clickable text rendering when in a public room
- [x] 3.6 Implement display name truncation with ellipsis when terminal is narrow
- [x] 3.7 Update `App.View()` to call `viewStatusLine()` as the first line above the peer list content
- [x] 3.8 Update `viewPeerList()` to remove the existing `viewConnectionStatus()` call

## 4. Display Name Editing

- [x] 4.1 Handle Enter key on display name region in `App.handleKey()` to enter edit mode
- [x] 4.2 When in edit mode, render an inline text input replacing the display name in the status line
- [x] 4.3 Handle character input during edit mode to build the new display name
- [x] 4.4 Handle Enter to confirm: validate non-empty, send display name change to server, update state
- [x] 4.5 Handle Escape to cancel: discard changes, exit edit mode, revert to previous name
- [x] 4.6 Handle empty name rejection: show error message in message log, exit edit mode

## 5. Public Room Popover Overlay

- [x] 5.1 Create `showRoomPopover()` method on `App` that initializes `roomPopover` with `NewPublicRoom()` and sets callbacks
- [x] 5.2 Create `hideRoomPopover()` method that sets `popoverVisible = false` and clears `roomPopover`
- [x] 5.3 Wire `OnClose` callback to `hideRoomPopover()` (stays in room)
- [x] 5.4 Wire `OnLeave` callback to send `leave-public-room`, then `hideRoomPopover()`, then revert status line to `[JOIN...]`
- [x] 5.5 Wire `OnJoin` callback to send `join-public-room` with `createIfInvalid: true`, handle response
- [x] 5.6 Create `viewRoomPopover()` method that renders the popover as a bordered box centered on the viewport
- [x] 5.7 Update `App.View()` to render the popover overlay when `popoverVisible` is true (overlay on top of peer list)
- [x] 5.8 Handle Tab/Shift+Tab for button navigation within the popover
- [x] 5.9 Handle Enter to activate the focused button in the popover
- [x] 5.10 Handle Escape to dismiss the popover (same as CLOSE)

## 6. Room State Synchronization

- [x] 6.1 Handle `PublicRoomMsg` in `App.Update()` to update `statusLine.PublicRoomCode` on room created/joined
- [x] 6.2 Handle `PublicRoomMsg` room left event to clear `statusLine.PublicRoomCode` and set discovery state to IP
- [x] 6.3 Handle `PublicRoomMsg` invalid room code event to show error in message log
- [x] 6.4 Auto-create room when `[JOIN...]` is clicked: send `create-public-room`, update state on response
- [x] 6.5 Update `DiscoveryState` based on whether `PublicRoomCode` is set (IP room = default, public room = code)

## 7. Main Wiring and Integration

- [x] 7.1 Wire `PublicRoomCreated`, `PublicRoomLeft`, `PublicRoomIDInvalid` event channels from client to TUI in `cmd/gopairdrop/main.go`
- [x] 7.2 Wire `DisplayName` and `DisplayNameChanged` event channels from client to TUI in `cmd/gopairdrop/main.go`
- [x] 7.3 Wire `PeerLeft` event to update discovery state when last peer leaves a public room
- [x] 7.4 Ensure `NewApp()` initializes `statusLine` with default values and `popoverVisible = false`
- [x] 7.5 Ensure `SetPublicRoomMode()` still works for the existing CLI `--join` path (non-popover mode)

## 8. Tests

- [x] 8.1 Add unit tests for `viewStatusLine()` covering all discovery states and truncation
- [x] 8.2 Add unit tests for display name validation (empty, valid, too long)
- [x] 8.3 Add unit tests for `StatusLineState` field updates
- [x] 8.4 Add integration test for the full JOIN... → create room → CLOSE flow
