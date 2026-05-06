// Package tui implements the PairDrop terminal UI using Bubbletea V2.
package tui

// State represents the current UI state.
type State int

const (
	StatePeerList State = iota
	StatePairing
	StatePublicRoom
	StateSendFile
	StateTransferProgress
	StateTextTransfer
)

// Peer represents a discovered PairDrop peer.
type Peer struct {
	ID           string
	DisplayName  string
	DeviceName   string
	RTCSupported bool
}

// TransferState tracks an active file transfer.
type TransferState struct {
	PeerID      string
	PeerName    string
	FileName    string
	TotalSize   int64
	BytesSent   int64
	BytesRecv   int64
	Direction   TransferDirection
	Status      TransferStatus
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

// Message represents a chat-like message in the log.
type Message struct {
	Role    MessageRole
	Text    string
	Time    string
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
