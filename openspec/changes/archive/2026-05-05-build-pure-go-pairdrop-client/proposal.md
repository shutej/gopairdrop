## Why

PairDrop is a popular, open-source local file sharing service (10.2k GitHub stars) that works like AirDrop in the browser. There is no native terminal client — the existing CLI tool (`pairdrop-cli`) is a Bash script that only works by constructing URLs and opening browsers, not by communicating with the server directly. A pure Go client would enable fast, scriptable, terminal-native file sharing that integrates with Unix workflows, dotfiles, and automation pipelines.

## What Changes

- Introduce a pure Go client that speaks the PairDrop WebSocket protocol directly (no browser, no Bash)
- Terminal UI (Bubbletea V2) that discovers peers on the local network, displays pairing QR codes, and manages public rooms
- Full file transfer support over WebRTC data channels (64KB chunked, with progress tracking)
- CLI subcommands for automation: `--send`, `--pair`, `--join`
- Nix flake development environment following the existing `vice` project pattern (gomod2nix, Go 1.26, golangci-lint)
- Connect to the public `pairdrop.net` server by default

## Capabilities

### New Capabilities
- `pairdrop-client`: WebSocket client that connects to PairDrop servers, handles device discovery, room management (IP, secret, public), and WebRTC signaling relay
- `file-transfer`: Binary file transfer over WebRTC data channels with 64KB chunking, partition-level ACK, and progress reporting
- `terminal-ui`: Bubbletea V2 TUI with peer list, pairing QR code display, public room join, and file transfer progress
- `cli-commands`: CLI subcommand interface (`--send`, `--pair`, `--join`) for scriptable automation

### Modified Capabilities
<!-- None — no existing specs to modify -->

## Impact

- **New dependencies**: `github.com/pions/webrtc/v4` (WebRTC), `github.com/gorilla/websocket` (WebSocket), QR code library, `golang.org/x/crypto` (SHA3-512)
- **New packages**: `internal/pairdrop/` (protocol client), `internal/webrtc/` (WebRTC wrapper), `internal/tui/` (Bubbletea V2 UI), `cmd/gopairdrop/` (entry point)
- **External system**: Connects to `wss://pairdrop.net/server` (public PairDrop instance) — no self-hosted server required
- **No breaking changes** to existing code (project is empty)
