## Why

The TUI has critical keyboard input wiring bugs that make the application largely unusable. The `q` key and `ctrl+c` never quit the program, the `PublicRoom` widget never receives key events (so typing room codes, tab navigation, and button activation all do nothing), and the room popover has no keyboard trigger. These are implementation defects — the UI components exist and are specified, but the main `App` model swallows all key events without delegating to its sub-components, and never returns a quit command.

## What Changes

- **Fix quit key**: `q` and `ctrl+c` will call `tea.Quit()` via the `Update` return path to properly exit the program.
- **Delegate keys to sub-widgets**: `App.Update` will route `tea.KeyPressMsg` to any focused sub-widget (`PublicRoom`, `roomPopover`) before handling global keys. Sub-widgets that are `tea.Model` instances get their `Update` called.
- **Wire popover trigger**: Add a key binding (e.g., `j` or `enter` when status line shows `[JOIN...]`) to open the room popover.
- **Add integration tests**: Full end-to-end tests via `teatest` v2 (using `WithInput`/`WithOutput` on `tea.Program`) covering: quit flow, peer navigation, public room create/join/close/leave, popover keyboard navigation, and display name editing.

## Capabilities

### Modified Capabilities

- `terminal-ui`: Keyboard handling requirements (quit, navigation, sub-widget delegation)
- `public-room-overlay`: Popover trigger and keyboard interaction requirements

## Impact

- `internal/tui/app.go` — `Update`, `handleKey`, `View` methods
- `internal/tui/publicroom.go` — `Update` delegation (minor, already implements `tea.Model`)
- `internal/tui/app_test.go` — new integration tests
- No API or wire protocol changes
- No new dependencies (teatest v2 is part of `charm.land/bubbletea/v2`)
