# gopairdrop

Pure Go client for [PairDrop](https://pairdrop.net) — AirDrop-like file sharing for the terminal.

## Features

- **Terminal UI**: Bubbletea V2 interface with peer discovery, pairing QR codes, and public rooms
- **File Transfer**: Full WebRTC-based file transfer with progress tracking
- **CLI Mode**: Scriptable file sending via command-line flags
- **Nix Support**: Development environment via Nix flakes

## Quick Start

### Nix (Recommended)

```bash
# Enable flake support (if not already enabled)
nix --experimental-features "nix-command flakes"

# Enter development shell
nix develop

# Build
nix build

# Run
./result/bin/gopairdrop
```

### Go

```bash
go build -o gopairdrop ./cmd/gopairdrop
./gopairdrop
```

## Usage

### Terminal UI (default)

```bash
./gopairdrop
```

Launches the interactive TUI showing discovered peers on your local network.

### CLI Mode

```bash
# Discover peers
./gopairdrop --verbose

# Send files to a peer
./gopairdrop --send-peer "MacBook" --send-files "file1.pdf,file2.jpg"

# Join a public room
./gopairdrop --join abc12

# Use a custom server
./gopairdrop --server "wss://pairdrop.example.com/server"
```

### Flags

| Flag | Description |
|------|-------------|
| `--server` | PairDrop server URL (default: `wss://pairdrop.net/server`) |
| `--verbose` | Enable debug logging |
| `--send-peer` | Peer name to send files to |
| `--send-files` | Comma-separated file paths to send |
| `--join` | Join public room by 5-character code |
| `--version` | Print version and exit |

## Architecture

```
cmd/gopairdrop/          ← Entry point (TUI + CLI dispatch)
internal/pairdrop/       ← WebSocket protocol client
internal/webrtc/         ← WebRTC wrapper (pions)
internal/tui/            ← Bubbletea V2 terminal UI
internal/pairdrop/transfer/ ← File/text transfer logic
```

## Development

```bash
# Enter Nix dev shell
nix develop

# Run tests
go test ./...

# Lint
golangci-lint run ./...

# Format
go fmt ./...
```

## License

GPL-3.0
