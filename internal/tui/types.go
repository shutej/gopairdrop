// Package tui implements the PairDrop terminal UI using Bubbletea V2.
package tui

import "time"

// State represents the current UI state.
type State int

const (
	StatePeerList State = iota
	StatePairing
	StatePublicRoom
	StateSendFile
	StateTransferProgress
	StateTextTransfer
	StateFilePicker
	StateTransferRequest
	StateTransferComplete
	StateTextSend
	StateTextReceive
	StatePairedDevices
)

// Peer represents a discovered PairDrop peer.
type Peer struct {
	ID           string
	DisplayName  string
	DeviceName   string
	RTCSupported bool
	RoomType     string // "ip", "secret", or "public"
}

// FileInfo describes a single file in a transfer request.
type FileInfo struct {
	Name string
	MIME string
	Size int64
}

// TransferState tracks an active file transfer.
type TransferState struct {
	PeerID    string
	PeerName  string
	FileName  string
	TotalSize int64
	BytesSent int64
	BytesRecv int64
	Direction TransferDirection
	Status    TransferStatus
	Files     []FileInfo
	FileIndex int
	StartTime time.Time
}

// TransferDirection indicates send or receive.
type TransferDirection int

const (
	DirSend TransferDirection = iota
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

// PairingState tracks the current pairing flow.
type PairingState struct {
	PairKey    string
	RoomSecret string
}

// PairedDevice describes a permanently paired device.
type PairedDevice struct {
	DisplayName string `json:"displayName"`
	DeviceName  string `json:"deviceName"`
	RoomSecret  string `json:"roomSecret"`
	AutoAccept  bool   `json:"autoAccept"`
}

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

// StatusLineState holds all data for rendering the status line.
type StatusLineState struct {
	DisplayName    string
	DeviceName     string
	Connection     ConnectionStatus
	Discovery      DiscoveryState
	PublicRoomCode string
	EditMode       bool
}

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
	PeerID string
}

// PeersMsg is a bubbletea message with the full peer list.
type PeersMsg struct {
	Peers []Peer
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
	BytesDone int64
	TotalSize int64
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

// --- Toast messages ---

// ToastMsg adds a toast notification to the UI.
type ToastMsg struct {
	Text     string
	Duration time.Duration
	Role     MessageRole
}

// ToastExpiredMsg fires when a toast should be dismissed.
type ToastExpiredMsg struct {
	ID int
}
