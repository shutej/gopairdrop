// Package tui implements the PairDrop terminal UI using Bubbletea V2.
package tui

import (
	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
)

// State represents the current UI state.
type State int

const (
	StatePeerList State = iota
	StatePairing
	StateTransferProgress
	StateFilePicker
	StateTransferRequest
	StateTransferComplete
	StateTextSend
	StateTextReceive
	StatePairedDevices
	StateRename
)

// Peer represents a discovered PairDrop peer.
type Peer struct {
	ID           string
	DisplayName  string
	DeviceName   string
	RTCSupported bool
	RoomType     string            // primary room type for display badge
	RoomTypes    map[string]string // roomType -> roomID (tracks multi-room membership)
}

// FileInfo describes a single file in a transfer request.
type FileInfo struct {
	Name string
	MIME string
	Size int64
}

// TransferDirection indicates send or receive.
type TransferDirection int

const (
	DirUnknown TransferDirection = iota
	DirSend
	DirRecv
)

// TransferStatus indicates the current status.
type TransferStatus int

const (
	StatusPending TransferStatus = iota
	StatusInProgress
	StatusComplete
	StatusFailed
)

// PublicRoomMode indicates create or join.
type PublicRoomMode int

const (
	ModeCreate PublicRoomMode = iota
	ModeJoin
)

// PairedDevice is an alias for the library-level paired device type.
type PairedDevice = pairdrop.PairedDevice

// Message represents a chat-like message in the log.
type Message struct {
	Role MessageRole
	Text string
	Time string
}

// MessageRole distinguishes message types.
type MessageRole int

const (
	RoleInfo MessageRole = iota
	RoleError
	RolePeerJoined
	RolePeerLeft
	RoleTransfer
	RoleSystem
)

// ConnectionStatus tracks the connection state.
type ConnectionStatus int

const (
	StatusDisconnected ConnectionStatus = iota
	StatusConnecting
	StatusConnected
	StatusReconnecting
)

// DiscoveryState tracks how the user is discoverable.
type DiscoveryState int

const (
	DiscoveryNone DiscoveryState = iota
	DiscoveryIP
	DiscoveryPublicRoom
)

// --- Bubbletea messages ---

// DisplayNameMsg is a bubbletea message for the initial display name from the server.
type DisplayNameMsg struct {
	DisplayName string
	DeviceName  string
}

// DisplayNameChangedMsg is a bubbletea message for a display name change.
type DisplayNameChangedMsg struct {
	DisplayName string
}

// ConnectionStatusMsg is a bubbletea message for connection status changes.
type ConnectionStatusMsg struct {
	Status ConnectionStatus
}

// PeerJoinedMsg is a bubbletea message when a peer joins.
type PeerJoinedMsg struct {
	Peer Peer
}

// PeerLeftMsg is a bubbletea message when a peer leaves.
type PeerLeftMsg struct {
	PeerID     string
	RoomType   string
	Disconnect bool
}

// PeersMsg is a bubbletea message with the peer list for a specific room.
type PeersMsg struct {
	Peers    []Peer
	RoomType string
	RoomID   string
}

// PeerDisplayNameChangedMsg is received when a remote peer changes their display name.
type PeerDisplayNameChangedMsg struct {
	PeerID      string
	DisplayName string
}

// --- Transfer messages ---

// TransferRequestMsg is received when a remote peer wants to send files.
type TransferRequestMsg struct {
	PeerID    string
	PeerName  string
	Files     []FileInfo
	TotalSize int64
}

// TransferResponseMsg is sent when the user accepts or rejects a transfer.
type TransferResponseMsg struct {
	PeerID   string
	Accepted bool
}

// TransferProgressMsg reports transfer progress from the protocol layer.
type TransferProgressMsg struct {
	PeerID    string
	FileName  string
	FileIndex int
	FileTotal int
	Progress  float64 // 0.0 to 1.0
	BytesDone int64   // overall transfer bytes done
	TotalSize int64   // overall transfer total size

	// Per-file progress (separate from overall transfer progress).
	FileBytesDone int64 // bytes done for the current file
	FileTotalSize int64 // total size of the current file
}

// TransferCompleteMsg signals a transfer finished successfully.
type TransferCompleteMsg struct {
	PeerID    string
	PeerName  string
	Direction TransferDirection
	Files     []FileInfo
	SaveDir   string
}

// TransferFailedMsg signals a transfer failure.
type TransferFailedMsg struct {
	PeerID string
	Error  string
}

// --- File selection ---

// FileSelectedMsg is sent when the user selects files in the file picker.
type FileSelectedMsg struct {
	Paths []string
}

// SendFilesMsg requests sending files to a peer.
type SendFilesMsg struct {
	PeerID string
	Paths  []string
}

// --- Text messages ---

// TextReceivedMsg signals incoming text from a peer.
type TextReceivedMsg struct {
	PeerID   string
	PeerName string
	Text     string
}

// TextSentMsg confirms text was sent.
type TextSentMsg struct {
	PeerID string
}

// SendTextMsg requests sending text to a peer.
type SendTextMsg struct {
	PeerID string
	Text   string
}

// --- Pairing messages ---

// PairingInitiatedMsg is received when pairing is initiated.
type PairingInitiatedMsg struct {
	PairKey    string
	RoomSecret string
}

// PairingJoinedMsg is received when a device joins via pairing.
type PairingJoinedMsg struct {
	RoomSecret string
	PeerID     string
}

// PairingFailedMsg is received when pairing fails.
type PairingFailedMsg struct {
	Reason string
}

// PairingCanceledMsg is received when pairing is canceled.
type PairingCanceledMsg struct{}

// PairingRateLimitMsg is received when pairing is rate-limited.
type PairingRateLimitMsg struct{}

// --- Paired device persistence messages ---

// SecretRoomDeletedMsg is received when the server deletes a secret room.
type SecretRoomDeletedMsg struct {
	RoomSecret string
}

// RoomSecretRegeneratedMsg is received when the server regenerates a room secret.
type RoomSecretRegeneratedMsg struct {
	OldRoomSecret string
	NewRoomSecret string
}

// --- Paired device loading ---

// PairedDevicesLoadedMsg delivers asynchronously loaded paired devices to the
// Update loop so that file I/O does not block the TUI goroutine.
type PairedDevicesLoadedMsg struct {
	Devices []PairedDevice
}

// HasPairedDevicesMsg tells the TUI whether the user has paired devices,
// so the status line can show "by paired devices" in the discovery text.
type HasPairedDevicesMsg struct {
	Has bool
}

// --- Toast types ---

// ToastRole determines the visual style of a toast notification.
type ToastRole int

const (
	ToastInfo    ToastRole = iota // Informational (default text color)
	ToastSuccess                  // Success (green)
	ToastWarning                  // Warning (yellow)
	ToastError                    // Error (red)
)

// --- Toast messages ---

// ToastExpiredMsg fires when the current toast should be cleared.
type ToastExpiredMsg struct {
	Seq int // Sequence number to avoid clearing newer messages.
}

// addMessageMsg is sent through msgCh to append a message to the log
// from outside the Bubbletea main loop (e.g. bridge goroutines).
type addMessageMsg struct {
	Role   MessageRole
	Format string
	Args   []any
}
