## 1. Project Setup

- [x] 1.1 Initialize Go module with `go mod init github.com/gopairdrop/gopairdrop`
- [x] 1.2 Create `flake.nix` following vice pattern (nixpkgs-unstable, flake-utils, gomod2nix, Go 1.26)
- [x] 1.3 Create `gomod2nix.toml` and verify `nix build` produces a working binary and verify `nix build` produces a working binary (hashes need gomod2nix to regenerate)
- [x] 1.4 Create `.envrc` with `use flake` for direnv integration
- [x] 1.5 Add `Makefile` with build, test, lint, fmt targets matching vice conventions
- [x] 1.6 Add dependencies: `gorilla/websocket`, `pion/webrtc/v4`, `golang.org/x/crypto`, QR code library

## 2. Protocol Client (internal/pairdrop)

- [x] 2.1 Define all WebSocket message types as Go structs (ws-config, display-name, peer-joined, peer-left, signal, request, files-transfer-response, header, partition, partition-received, progress, file-transfer-complete, text, create-public-room, public-room-created, join-public-room, public-room-id-invalid, leave-public-room, public-room-left, pair-device-initiate, pair-device-initiated, pair-device-join, pair-device-joined, pair-device-join-key-invalid, pair-device-cancel, pair-device-canceled, disconnect, ping, pong, room-secrets, room-secrets-deleted, display-name-changed)
- [x] 2.2 Implement WebSocket client that connects to `wss://pairdrop.net/server` with query parameters (webrtc_supported, peer_id, peer_id_hash)
- [x] 2.3 Implement peer ID generation (UUID v4) and SHA3-512 hash computation
- [x] 2.4 Implement ping/pong keep-alive with automatic reconnection after 10 missed pongs
- [x] 2.5 Implement `join-ip-room` and parse `peer-joined`/`peers`/`peer-left` messages
- [x] 2.6 Implement room management: create-public-room, join-public-room, leave-public-room
- [x] 2.7 Implement pairing flow: pair-device-initiate, pair-device-join, pair-device-cancel
- [x] 2.8 Implement WebRTC signaling relay: send/receive SDP offer/answer and ICE candidates via WebSocket
- [x] 2.9 Write unit tests for message encoding/decoding (JSON round-trip tests) (JSON round-trip tests)

## 3. WebRTC Wrapper (internal/webrtc)

- [x] 3.1 Create `Connection` type wrapping `pion/webrtc.PeerConnection` with STUN/TURN config from ws-config
- [x] 3.2 Implement `CreateDataChannel(label string)` for initiating outbound data channels
- [x] 3.3 Implement SDP offer/answer negotiation flow (CreateOffer/SetLocalDescription/CreateAnswer/SetLocalDescription)
- [x] 3.4 Implement ICE trickle: gather candidates and relay via signaling
- [x] 3.5 Handle data channel open/close/binary message events
- [x] 3.6 Write integration test: connect two local PeerConnections and exchange a small binary payload

## 4. File Transfer (internal/pairdrop/transfer)

- [x] 4.1 Implement `FileChunker` that reads a file and produces 64KB chunks
- [x] 4.2 Implement partition-level ACK: send `partition` message at every 1MB, wait for `partition-received` ACK
- [x] 4.3 Implement file transfer initiator: send `header`, stream chunks, handle `file-transfer-complete`
- [x] 4.4 Implement file transfer recipient: receive `header`, accept/reject, stream chunks, send ACKs
- [x] 4.5 Implement text transfer: base64-encode/decode UTF-8 text, send/receive `text` messages
- [x] 4.6 Implement multi-file transfer (sequential, one file at a time)
- [x] 4.7 Write integration test: transfer a 5MB file between two local peers and verify integrity

## 5. Terminal UI (internal/tui)

- [x] 5.1 Create main `App` model following vice pattern (MessageList, Loader, InputEditor, Footer, PeerList)
- [x] 5.2 Implement peer list viewport: scrollable list showing displayName, deviceName, rtcSupported status
- [x] 5.3 Implement peer selection: arrow keys to navigate, Enter to select
- [x] 5.4 Implement QR code renderer: generate QR from 6-digit pairKey or 5-char room code, render as ANSI color blocks in a viewport
- [x] 5.5 Implement pairing flow view: show QR code + numeric code, cancel button
- [x] 5.6 Implement public room view: create room (shows QR+code), join room (input field for 5-char code)
- [x] 5.7 Implement file transfer progress view: spinner, file name, size, percentage, bytes transferred
- [x] 5.8 Implement incoming transfer prompt: accept/reject dialog
- [x] 5.9 Implement window resize handling (propagate tea.WindowSizeMsg to all sub-components)
- [x] 5.10 Implement footer with connection status (connected/disconnecting/reconnecting)
- [x] 5.11 Wire TUI to protocol client: App sends protocol commands, protocol client emits tea.Msg updates
- [x] 5.12 Write TUI tests for key handling (arrow keys, Enter, Ctrl+C, Escape) (arrow keys, Enter, Ctrl+C, Escape)

## 6. CLI Commands

- [x] 6.1 Implement `--send` flag: parse peer name or room code + file paths, run headless transfer: parse peer name or room code + file paths, run headless transfer
- [x] 6.2 Implement `--pair` flag: initiate pairing, display QR code and pairKey, wait for join or timeout (60s): initiate pairing, display QR code and pairKey, wait for join or timeout (60s)
- [x] 6.3 Implement `--join` flag: join public room, display peers, timeout after 30s of no activity: join public room, display peers, timeout after 30s of no activity
- [x] 6.4 Implement `--server` flag to override default pairdrop.net URL
- [x] 6.5 Implement `--verbose` flag for debug logging
- [x] 6.6 Handle rate limiting errors with exponential backoff in CLI mode with exponential backoff in CLI mode
- [x] 6.7 Write CLI tests: verify argument parsing, error messages for missing peers/files: verify argument parsing, error messages for missing peers/files

## 7. Entry Point (cmd/gopairdrop)

- [x] 7.1 Implement `main.go` with TUI default mode and CLI subcommand dispatch
- [x] 7.2 Implement flag parsing: `--send`, `--pair`, `--join`, `--server`, `--verbose`
- [x] 7.3 Implement signal handling (SIGINT/SIGTERM for clean shutdown)
- [x] 7.4 Implement log file setup (matching vice pattern: `~/.local/share/gopairdrop/gopairdrop.log`)
- [x] 7.5 Add version flag (`--version`) with ldflags support

## 8. Polish & Documentation

- [x] 8.1 Add README.md with usage examples, screenshots, and build instructions
- [x] 8.2 Add `.gitignore` for build artifacts, logs, and nix store
- [x] 8.3 Run `make check` (lint + test-coverage) and ensure all checks pass
- [x] 8.4 Verify `nix build` produces a working binary
- [x] 8.5 Test end-to-end: two terminal sessions exchanging files via pairdrop.net
