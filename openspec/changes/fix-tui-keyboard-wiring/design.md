## Context

The TUI (`internal/tui/app.go`) is built with Bubbletea v2 and uses a monolithic `Update` method that intercepts all `tea.KeyPressMsg` events. Sub-widgets like `PublicRoom` (`publicroom.go`) and `roomPopover` are also `tea.Model` instances with their own `Update` + `handleKey` methods, but the main `App.Update` never delegates key events to them. Additionally, `handleKey` returns `*App` (not `(*App, tea.Cmd)`), so there's no path to return `tea.Quit` as a command.

The `Update` method signature in Bubbletea v2 is:
```go
func (m Model, msg Msg) (Model, Cmd)
```

But `App.handleKey` returns only `*App`, and `Update` always returns `nil` for the command:
```go
case tea.KeyPressMsg:
    return a.handleKey(msg), nil  // ← command is always nil
```

This means even if `handleKey` knew about quitting, the quit command would be discarded.

## Goals / Non-Goals

**Goals:**
- Fix `q` / `ctrl+c` to properly quit the program
- Route key events to active sub-widgets (`PublicRoom`, `roomPopover`) before handling global keys
- Wire a keyboard trigger for the room popover
- Add comprehensive integration tests using Bubbletea v2's `WithInput`/`WithOutput` program options

**Non-Goals:**
- Refactoring the entire App into a component tree (that's a future improvement)
- Adding new keyboard shortcuts beyond what's needed to make existing UI functional
- Changing the PublicRoom widget's internal key handling logic
- Adding mouse support

## Decisions

### Decision 1: Make handleKey return (tea.Model, tea.Cmd)

**Current**: `handleKey` returns `*App`, `Update` discards the command.
**Proposed**: `handleKey` returns `(*App, tea.Cmd)`. When a quit key is pressed, return `(a, func() tea.Msg { return tea.Quit() })`.

**Rationale**: This is the minimal change. Bubbletea v2's `Update` returns `(Model, Cmd)`, and `tea.Quit()` returns a `Msg` that can be wrapped in a `Cmd`. The program loop checks for quit messages in its internal dispatch.

**Alternative**: Check for `q`/`ctrl+c` in `Update` directly before calling `handleKey`. This is simpler but scatters quit logic.

### Decision 2: Delegate key events to focused sub-widgets

**Current**: `App.Update` handles all keys in a single `handleKey` method.
**Proposed**: Before `handleKey` processes a key, check if a sub-widget is active and delegate:

```
App.Update(KeyPressMsg)
  └── if popoverVisible && roomPopover != nil:
        roomPopover.Update(msg) → updates roomPopover state
  └── else if state == StatePublicRoom && publicRoom != nil:
        publicRoom.Update(msg) → updates publicRoom state
  └── else:
        handleKey(msg) → global keys
```

**Rationale**: `PublicRoom` and `roomPopover` are already `tea.Model` instances with complete key handling. Delegating to them is the natural Bubbletea pattern — a parent model delegates to child models.

**Alternative**: Flatten all key handling into `App.handleKey` with nested switch statements. This would be more code and harder to maintain, and duplicates the logic already in the sub-widgets.

### Decision 3: Use `j` key to toggle room popover

**Current**: `showRoomPopover()` exists but has no trigger. Footer shows `[JOIN...]` in the status line right region.
**Proposed**: When `showInput` is false and status line shows `[JOIN...]`, pressing `j` opens the popover. `Escape` closes it.

**Rationale**: `j` is a natural mnemonic for "join" and doesn't conflict with existing bindings (up, down, enter, esc, q, ctrl+c). The existing `showRoomPopover`/`hideRoomPopover` methods already handle the state management.

**Alternative**: Use `enter` when the status line is focused. But enter is already used for peer selection and input confirmation, creating ambiguity about context.

### Decision 4: Integration tests use WithInput/WithOutput

**Current**: Unit tests call `handleKey` directly on `*App`.
**Proposed**: Integration tests create a `tea.Program` with `WithInput` (string reader) and `WithOutput` (bytes buffer), then run `p.Run()` in a goroutine, inject keystrokes via `p.Send()`, and assert on output.

**Rationale**: Bubbletea v2 doesn't have a separate `teatest` package. The `WithInput`/`WithOutput` options provide the same functionality. This tests the full program loop including the `Update` → `View` → output rendering pipeline.

**Alternative**: Use `tea.NewProgram` with `WithInput(io.NopCloser(strings.NewReader(...)))`. This is essentially the same approach.

## Risks / Trade-offs

| Risk | Mitigation |
|------|-----------|
| Delegating to sub-widgets could create infinite message loops if sub-widgets send messages back to the parent | Sub-widgets return `(Model, Cmd)` — they don't send messages up. State changes are reflected in the returned model, which the caller assigns. |
| `PublicRoom.Update` returns `(*PublicRoom, tea.Cmd)` not `(tea.Model, tea.Cmd)` — type mismatch with `tea.Model` interface | `App` won't call `Update` generically. It will call `publicRoom.Update(msg)` directly, assigning the result back to `a.publicRoom`. Same for `roomPopover`. |
| Integration tests with full program loop could be slow or flaky | Tests use `WithInput` from strings (no real TTY), run with minimal FPS, and use short timeouts. Each test is self-contained. |
| Adding `j` key binding could conflict with future features | `j` is not currently bound. If a conflict arises later, it's a trivial rename — low cost. |

## Migration Plan

This is a pure bugfix — no migration needed. The behavior changes are:
1. `q` / `ctrl+c` now quit (was: no-op)
2. Keys in public room / popover now work (was: no-op)
3. `j` opens room popover (new)

Existing tests in `app_test.go` will need updates where they assert on behaviors that are changing (e.g., `TestApp_HandleKey_Q` currently asserts state is unchanged — after the fix, the model should quit).
