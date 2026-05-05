## Context

PairDrop is a Node.js/JavaScript application that provides AirDrop-like file sharing via web browsers. It uses WebSocket for signaling/discovery and WebRTC data channels for peer-to-peer file transfer. The public instance at `pairdrop.net` serves as the reference server.

The existing `pairdrop-cli` is a Bash script that constructs URLs with base64-encoded file data and opens them in a browser — it does not speak the PairDrop protocol. There is no native terminal client.

This project starts from an empty Go module with OpenSpec configured. The `vice` project at `../vice` provides the reference pattern for Go project structure, Nix flake setup, and Bubbletea V2 TUI architecture.

## Goals / Non-Goals

**Goals:**
- Pure Go client implementing the full PairDrop WebSocket protocol
- Bubbletea V2 terminal UI for interactive use (peer discovery, pairing, public rooms)
- Full file transfer over WebRTC data channels with progress tracking
- CLI subcommands for automation (`--send`, `--pair`, `--join`)
- Nix flake dev environment with gomod2nix, matching `vice` pattern
- Connect to public `pairdrop.net` server by default

**Non-Goals:**
- Self-hosted PairDrop server implementation
- Browser extension or web app
- iOS/Android native apps
- HEIC/HEIF image conversion (handled by browser PairDrop, not needed in terminal)
- WebSocket fallback for file transfer (WebRTC only for v1)
- Persistent pairing storage (pairing codes shown per-session)

## Decisions

### D1: Use `pions/webrtc/v4` for WebRTC
**Decision**: Use the pions/webrtc library (Go-native WebRTC implementation) for all WebRTC operations.

**Rationale**: pions is the most mature pure-Go WebRTC implementation with full support for SDP negotiation, ICE trickle, and data channels. All dependencies are pure Go (no CGO), which keeps the build simple across platforms.

**Alternatives considered**:
- `dtls-dart/go-webrtc` (CGO-based, wraps libwebrtc) — heavier, requires CGO toolchain
- Custom WebRTC over raw UDP — reinventing a massive protocol, not practical

### D2: Use `gorilla/websocket` for WebSocket client
**Decision**: Use gorilla/websocket for the WebSocket client connection.

**Rationale**: Already available as an indirect dependency in the vice project's dependency tree, suggesting it is well-established in the Go ecosystem. Simpler API than nhooyr.io/websocket for our use case (JSON message framing, ping/pong handling).

**Alternatives considered**:
- `nhooyr.io/websocket` — more modern API but requires adding a new dependency

### D3: QR codes rendered as ANSI color blocks in Bubbletea V2 viewport
**Decision**: Render QR codes as colored rectangles within a Bubbletea V2 viewport component, not as terminal unicode block characters.

**Rationale**: ANSI color blocks produce pixel-perfect QR codes that work reliably with phone camera QR scanners. Block character rendering (▀▄█) can produce blurry or misaligned codes on some terminals. The viewport approach integrates naturally with the vice-style TUI architecture.

**Alternatives considered**:
- Terminal unicode block characters — lighter weight but less reliable for scanning
- `qrterminal` library — prints directly to stdout, doesn't integrate with Bubbletea V2

### D4: Single binary with TUI default + CLI subcommands
**Decision**: The default invocation (`gopairdrop`) launches the Bubbletea V2 TUI. CLI subcommands (`--send`, `--pair`, `--join`) run headless without a TUI.

**Rationale**: The TUI is the primary UX — it's what makes this a "terminal AirDrop" experience. CLI subcommands serve automation needs without requiring a separate binary. This mirrors vice's `--stdio` vs TUI mode split.

**Alternatives considered**:
- Separate binaries (`gopairdrop-tui`, `gopairdrop-cli`) — more binaries to maintain
- TUI-only with no CLI — loses automation capability

### D5: Architecture mirrors vice's package structure
**Decision**: Follow the same internal/visibility pattern as vice:
- `cmd/gopairdrop/main.go` — entry point
- `internal/pairdrop/` — protocol client (WebSocket + signaling)
- `internal/webrtc/` — WebRTC wrapper (pions abstraction)
- `internal/tui/` — Bubbletea V2 components
- `internal/tui` imports only `internal/pairdrop`, never `internal/webrtc` directly (TUI stays protocol-agnostic)

**Rationale**: Proven pattern from vice. The `internal/` visibility rule prevents accidental coupling. The TUI depends on the protocol client interface, not the WebRTC implementation.

## Risks / Trade-offs

| Risk | Impact | Mitigation |
|------|--------|------------|
| pions/webrtc API complexity | High — WebRTC negotiation in Go is verbose and error-prone | Start with a minimal proof-of-concept: connect to pairdrop.net, exchange a single file. Wrap pions in a thin abstraction layer. |
| WebRTC connectivity behind NATs/firewalls | Medium — P2P may fail for some users | pairdrop.net provides STUN/TURN servers via ws-config. pions uses these automatically. Fallback to WS-only transfer can be added later. |
| Terminal QR code scanning reliability | Low — some terminals don't support enough colors | Test on common terminals (iTerm2, Terminal.app, kitty, alacritty). Fallback to unicode block rendering if needed. |
| pairdrop.net rate limiting | Low — 10 pair-device-join attempts per 10s | Implement exponential backoff in CLI subcommands. Show clear error messages. |
| Large file transfers blocking the TUI | Medium — sending a multi-GB file could freeze the terminal | Run WebRTC transfer in a background goroutine. Report progress via tea.Msg to the TUI. |

## Open Questions

1. **Should the TUI support multiple server instances?** Currently scoped to pairdrop.net only. A `--server` flag would enable self-hosted instances but adds configuration complexity.
2. **How to handle the `peer_id_hash` (SHA3-512) generation?** The PairDrop server uses a `server_secret` for hashing. The client needs to generate this correctly — the hash is `SHA3-512(server_secret + SHA3-512(peer_id))`. The server_secret is known (it's served in the HTML page or ws-config response).
3. **Should we support the WebSocket file transfer fallback?** The protocol supports it (`ws-chunk` messages) but it's slower than WebRTC. Out of scope for v1 but the protocol client should be structured to support it later.
