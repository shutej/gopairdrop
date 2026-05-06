# AGENTS.md

## Project Overview

gopairdrop is a pure Go TUI/CLI client for PairDrop (AirDrop-like file sharing).
It connects to PairDrop servers via WebSocket, discovers peers, and transfers
files over WebRTC data channels. Licensed GPL-3.0.

## Tech Stack

- **Language:** Go 1.26+
- **TUI:** Bubbletea V2 + Bubbles V2 + Lipgloss V2
- **WebSocket:** gorilla/websocket
- **WebRTC:** pion/webrtc v4
- **Dev environment:** Nix flakes (`nix develop`)

## Repository Layout

```
cmd/gopairdrop/        Entry point
internal/
  pairdrop/            WebSocket protocol client, message types
    transfer/          File transfer manager
  webrtc/              WebRTC peer connection wrapper
  tui/                 Bubbletea TUI (app model, components)
openspec/              Spec-driven design documents
  specs/               Active specifications
  changes/             Design proposals (active and archived)
```

## Build & Run

```bash
nix develop                              # Enter dev shell (recommended)
make build                               # Build to bin/gopairdrop
make test                                # Run tests (gotestsum --format testdox)
make test-race                           # Tests with race detector
make test-coverage                       # Tests with coverage (15% threshold)
make lint                                # golangci-lint + govulncheck + go mod tidy -diff
make fmt                                 # goimports + gofmt
make check                               # lint + test-coverage
make all                                 # check + build
```

Always run `make check` before considering work complete.

## Testing

- Unit tests live alongside source files (`*_test.go`).
- Integration tests (`internal/pairdrop/integration_test.go`) require
  `PAIRDROP_INTEGRATION=1` and hit the live pairdrop.net server. Do not run
  these in CI or casually -- they have rate limits (10 pair-device joins per
  10 seconds).
- Use `gotestsum --format testdox ./...` (or `make test`) as the test runner.
- Coverage threshold is 15%. New code should include tests.

## Code Conventions

- All application code lives under `internal/`. No exported packages.
- Channel-based event architecture: `ClientEvents` uses buffered Go channels
  for 25+ message types with non-blocking send via select/default.
- TUI uses a state machine (`State` enum in `internal/tui/types.go`).
- Message parsing uses type-discriminated JSON unmarshaling via `ParseMessage()`.
- Message types are string constants, not raw string literals.
- No external CLI framework -- flags are parsed manually.

## Style

- Run `make fmt` (goimports + gofmt) before committing.
- No explicit golangci-lint config file -- defaults apply.
- Keep functions focused. The TUI `Update` method is already large; prefer
  extracting helpers over growing it further.
- Prefer table-driven tests.

## Spec-Driven Development

This project uses openspec for requirements and design. Before implementing
a significant feature:

1. Read the relevant spec under `openspec/specs/`.
2. Check `openspec/changes/` for active design proposals.
3. Implementation should satisfy the spec. If the spec is wrong or incomplete,
   update it as part of the change.

## Common Pitfalls

- **GOTOOLDIR mismatch:** The Makefile clears `GOTOOLDIR` to work around a
  Nix/Go version mismatch. If you see "version does not match go tool version",
  make sure you're using `make` targets or have `export GOTOOLDIR=` set.
- **Bubbletea V2:** This uses Bubbletea V2 (`charm.land/bubbletea/v2`), not V1.
  The API is different -- check V2 docs, not V1.
- **WebRTC complexity:** The pion/webrtc stack has many transitive dependencies.
  Avoid adding WebRTC-adjacent libraries without checking for overlap.
- **Integration tests against live server:** These are rate-limited. Don't loop
  them or run them in watch mode.
