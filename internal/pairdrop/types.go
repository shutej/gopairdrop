// Package pairdrop implements the PairDrop WebSocket protocol client.
package pairdrop

import "encoding/json"

// MessageType identifies the kind of WebSocket message.
type MessageType string

const (
	MessageWSConfig                 MessageType = "ws-config"
	MessageDisplayName              MessageType = "display-name"
	MessagePing                     MessageType = "ping"
	MessagePong                     MessageType = "pong"
	MessageDisconnect               MessageType = "disconnect"
	MessageJoinIPRoom               MessageType = "join-ip-room"
	MessagePeerJoined               MessageType = "peer-joined"
	MessagePeers                    MessageType = "peers"
	MessagePeerLeft                 MessageType = "peer-left"
	MessageRoomSecrets              MessageType = "room-secrets"
	MessageRoomSecretsDeleted       MessageType = "room-secrets-deleted"
	MessageSecretRoomDeleted        MessageType = "secret-room-deleted"
	MessageRegenerateRoomSecret     MessageType = "regenerate-room-secret"
	MessageRoomSecretRegenerated    MessageType = "room-secret-regenerated"
	MessagePairDeviceInitiate       MessageType = "pair-device-initiate"
	MessagePairDeviceInitiated      MessageType = "pair-device-initiated"
	MessagePairDeviceJoin           MessageType = "pair-device-join"
	MessagePairDeviceJoined         MessageType = "pair-device-joined"
	MessagePairDeviceJoinKeyInvalid MessageType = "pair-device-join-key-invalid"
	MessagePairDeviceCancel         MessageType = "pair-device-cancel"
	MessagePairDeviceCanceled       MessageType = "pair-device-canceled"
	MessageJoinKeyRateLimit         MessageType = "join-key-rate-limit"
	MessageCreatePublicRoom         MessageType = "create-public-room"
	MessagePublicRoomCreated        MessageType = "public-room-created"
	MessageJoinPublicRoom           MessageType = "join-public-room"
	MessagePublicRoomIDInvalid      MessageType = "public-room-id-invalid"
	MessageLeavePublicRoom          MessageType = "leave-public-room"
	MessagePublicRoomLeft           MessageType = "public-room-left"
	MessageSignal                   MessageType = "signal"
	MessageWSChunk                  MessageType = "ws-chunk"
	MessageRequest                  MessageType = "request"
	MessageFilesTransferResponse    MessageType = "files-transfer-response"
	MessageHeader                   MessageType = "header"
	MessagePartition                MessageType = "partition"
	MessagePartitionReceived        MessageType = "partition-received"
	MessageProgress                 MessageType = "progress"
	MessageFileTransferComplete     MessageType = "file-transfer-complete"
	MessageMessageTransferComplete  MessageType = "message-transfer-complete"
	MessageText                     MessageType = "text"
	MessageDisplayNameChanged       MessageType = "display-name-changed"
)

// WSConfig is sent by the server after connection.
type WSConfig struct {
	Type     MessageType     `json:"type"`
	WSConfig WSConfigDetails `json:"wsConfig"`
}

type WSConfigDetails struct {
	RTCConfig  RTCConfig `json:"rtcConfig"`
	WSFallback bool      `json:"wsFallback"`
}

type RTCConfig struct {
	SDPSemantics string      `json:"sdpSemantics"`
	ICEServers   []ICEServer `json:"iceServers"`
}

type ICEServer struct {
	URL        string `json:"urls"`
	Username   string `json:"username,omitempty"`
	Credential string `json:"credential,omitempty"`
}

// DisplayName is sent by the server after connection is initialized.
type DisplayName struct {
	Type        MessageType `json:"type"`
	DisplayName string      `json:"displayName"`
	DeviceName  string      `json:"deviceName"`
	PeerID      string      `json:"peerId"`
	PeerIDHash  string      `json:"peerIdHash"`
}

// PeerName contains the name info for a peer.
type PeerName struct {
	DisplayName string `json:"displayName"`
	DeviceName  string `json:"deviceName"`
}

// PeerInfo represents a discovered peer.
type PeerInfo struct {
	ID           string   `json:"id"`
	Name         PeerName `json:"name"`
	RTCSupported bool     `json:"rtcSupported"`
}

// PeerJoined is broadcast when a new peer joins a room.
type PeerJoined struct {
	Type     MessageType `json:"type"`
	Peer     PeerInfo    `json:"peer"`
	RoomType string      `json:"roomType"`
	RoomID   string      `json:"roomId"`
}

// Peers lists all existing peers in a room.
type Peers struct {
	Type     MessageType `json:"type"`
	Peers    []PeerInfo  `json:"peers"`
	RoomType string      `json:"roomType"`
	RoomID   string      `json:"roomId"`
}

// PeerLeft notifies that a peer has left a room.
type PeerLeft struct {
	Type       MessageType `json:"type"`
	PeerID     string      `json:"peerId"`
	RoomType   string      `json:"roomType"`
	RoomID     string      `json:"roomId"`
	Disconnect bool        `json:"disconnect"`
}

// RoomSecrets sends stored room secrets to the server.
type RoomSecrets struct {
	Type        MessageType `json:"type"`
	RoomSecrets []string    `json:"roomSecrets"`
}

// RoomSecretsDeleted removes room secrets.
type RoomSecretsDeleted struct {
	Type        MessageType `json:"type"`
	RoomSecrets []string    `json:"roomSecrets"`
}

// SecretRoomDeleted notifies a room was deleted.
type SecretRoomDeleted struct {
	Type       MessageType `json:"type"`
	RoomSecret string      `json:"roomSecret"`
}

// RegenerateRoomSecret requests a secret upgrade.
type RegenerateRoomSecret struct {
	Type       MessageType `json:"type"`
	RoomSecret string      `json:"roomSecret"`
}

// RoomSecretRegenerated notifies a secret was upgraded.
type RoomSecretRegenerated struct {
	Type          MessageType `json:"type"`
	OldRoomSecret string      `json:"oldRoomSecret"`
	NewRoomSecret string      `json:"newRoomSecret"`
}

// PairDeviceInitiate starts the pairing flow.
type PairDeviceInitiate struct {
	Type MessageType `json:"type"`
}

// PairDeviceInitiated is the server response with a pairing code.
type PairDeviceInitiated struct {
	Type       MessageType `json:"type"`
	RoomSecret string      `json:"roomSecret"`
	PairKey    string      `json:"pairKey"`
}

// PairDeviceJoin sends a pairing code to join.
type PairDeviceJoin struct {
	Type    MessageType `json:"type"`
	PairKey string      `json:"pairKey"`
}

// PairDeviceJoined confirms a successful pairing join.
type PairDeviceJoined struct {
	Type       MessageType `json:"type"`
	RoomSecret string      `json:"roomSecret"`
	PeerID     string      `json:"peerId"`
}

// PairDeviceJoinKeyInvalid is sent when the pairing code is wrong.
type PairDeviceJoinKeyInvalid struct {
	Type    MessageType `json:"type"`
	PairKey string      `json:"pairKey"`
}

// PairDeviceCancel cancels the pairing flow.
type PairDeviceCancel struct {
	Type    MessageType `json:"type"`
	PairKey string      `json:"pairKey"`
}

// PairDeviceCanceled confirms pairing was canceled.
type PairDeviceCanceled struct {
	Type    MessageType `json:"type"`
	PairKey string      `json:"pairKey"`
}

// JoinKeyRateLimit is sent when too many pairing attempts are made.
type JoinKeyRateLimit struct {
	Type MessageType `json:"type"`
}

// CreatePublicRoom creates a new public room.
type CreatePublicRoom struct {
	Type MessageType `json:"type"`
}

// PublicRoomCreated returns the room ID.
type PublicRoomCreated struct {
	Type   MessageType `json:"type"`
	RoomID string      `json:"roomId"`
}

// JoinPublicRoom joins an existing public room.
type JoinPublicRoom struct {
	Type            MessageType `json:"type"`
	PublicRoomID    string      `json:"publicRoomId"`
	CreateIfInvalid bool        `json:"createIfInvalid,omitempty"`
}

// PublicRoomIDInvalid is sent when the room code doesn't exist.
type PublicRoomIDInvalid struct {
	Type         MessageType `json:"type"`
	PublicRoomID string      `json:"publicRoomId"`
}

// LeavePublicRoom leaves the current public room.
type LeavePublicRoom struct {
	Type MessageType `json:"type"`
}

// PublicRoomLeft confirms the room was left.
type PublicRoomLeft struct {
	Type MessageType `json:"type"`
}

// Signal carries WebRTC signaling (SDP or ICE) through the WebSocket.
type Signal struct {
	Type     MessageType         `json:"type"`
	To       string              `json:"to,omitempty"`
	Sender   *PeerInfo           `json:"sender,omitempty"`
	RoomType string              `json:"roomType,omitempty"`
	RoomID   string              `json:"roomId,omitempty"`
	SDP      *SessionDescription `json:"sdp,omitempty"`
	ICE      *ICECandidate       `json:"ice,omitempty"`
}

type SessionDescription struct {
	Type string `json:"type"` // "offer" or "answer"
	SDP  string `json:"sdp"`
}

type ICECandidate struct {
	Candidate     string `json:"candidate"`
	SDPMid        string `json:"sdpMid,omitempty"`
	SDPMLineIndex uint16 `json:"sdpMLineIndex,omitempty"`
}

// WSChunk is a base64-encoded binary chunk used when WebRTC is unavailable.
type WSChunk struct {
	Type     MessageType `json:"type"`
	To       string      `json:"to"`
	RoomType string      `json:"roomType"`
	RoomID   string      `json:"roomId"`
	Chunk    string      `json:"chunk"`
}

// FileHeaderItem describes a single file in a transfer request.
type FileHeaderItem struct {
	Name string `json:"name"`
	MIME string `json:"mime"`
	Size int64  `json:"size"`
}

// Request initiates a file transfer.
type Request struct {
	Type             MessageType      `json:"type"`
	Sender           *PeerInfo        `json:"sender,omitempty"`
	Header           []FileHeaderItem `json:"header"`
	TotalSize        int64            `json:"totalSize"`
	ImagesOnly       bool             `json:"imagesOnly,omitempty"`
	ThumbnailDataURL string           `json:"thumbnailDataUrl,omitempty"`
}

// FilesTransferResponse is the accept/reject of a file transfer.
type FilesTransferResponse struct {
	Type     MessageType `json:"type"`
	Accepted bool        `json:"accepted"`
	Reason   string      `json:"reason,omitempty"`
}

// FileHeader is sent before streaming file chunks.
type FileHeader struct {
	Type MessageType `json:"type"`
	Size int64       `json:"size"`
	Name string      `json:"name"`
	MIME string      `json:"mime"`
}

// Partition signals a 1MB boundary in the transfer.
type Partition struct {
	Type   MessageType `json:"type"`
	Offset int64       `json:"offset"`
}

// PartitionReceived is the ACK for a partition.
type PartitionReceived struct {
	Type   MessageType `json:"type"`
	Offset int64       `json:"offset"`
}

// Progress reports transfer progress (0.0 to 1.0).
type Progress struct {
	Type     MessageType `json:"type"`
	Progress float64     `json:"progress"`
}

// FileTransferComplete signals a file transfer finished.
type FileTransferComplete struct {
	Type MessageType `json:"type"`
}

// MessageTransferComplete signals all messages in a batch are done.
type MessageTransferComplete struct {
	Type MessageType `json:"type"`
}

// Text carries a text message (base64-encoded UTF-8).
type Text struct {
	Type     MessageType `json:"type"`
	To       string      `json:"to"`
	RoomType string      `json:"roomType"`
	RoomID   string      `json:"roomId"`
	Text     string      `json:"text"`
}

// DisplayNameChanged notifies a peer of a display name change.
// Sent peer-to-peer over WebRTC data channels (matching the web client behavior).
type DisplayNameChanged struct {
	Type        MessageType `json:"type"`
	DisplayName string      `json:"displayName"`
}

// Ping is the server's keep-alive ping (application-level, not WebSocket-level).
type Ping struct {
	Type MessageType `json:"type"`
}

// Pong is the client's keep-alive response to a server ping.
type Pong struct {
	Type MessageType `json:"type"`
}

// Disconnect signals client disconnection.
type Disconnect struct {
	Type MessageType `json:"type"`
}

// RawMessage is a generic WebSocket message used for parsing.
type RawMessage map[string]json.RawMessage

// ParseMessage dispatches a raw JSON message to the appropriate typed struct.
func ParseMessage(data []byte) (any, error) {
	var wrapper struct {
		Type MessageType `json:"type"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}

	var msg any
	switch wrapper.Type {
	case MessageWSConfig:
		msg = &WSConfig{}
	case MessageDisplayName:
		msg = &DisplayName{}
	case MessagePeerJoined:
		msg = &PeerJoined{}
	case MessagePeers:
		msg = &Peers{}
	case MessagePeerLeft:
		msg = &PeerLeft{}
	case MessageRoomSecrets:
		msg = &RoomSecrets{}
	case MessageRoomSecretsDeleted:
		msg = &RoomSecretsDeleted{}
	case MessageSecretRoomDeleted:
		msg = &SecretRoomDeleted{}
	case MessageRegenerateRoomSecret:
		msg = &RegenerateRoomSecret{}
	case MessageRoomSecretRegenerated:
		msg = &RoomSecretRegenerated{}
	case MessagePairDeviceInitiate:
		msg = &PairDeviceInitiate{}
	case MessagePairDeviceInitiated:
		msg = &PairDeviceInitiated{}
	case MessagePairDeviceJoin:
		msg = &PairDeviceJoin{}
	case MessagePairDeviceJoined:
		msg = &PairDeviceJoined{}
	case MessagePairDeviceJoinKeyInvalid:
		msg = &PairDeviceJoinKeyInvalid{}
	case MessagePairDeviceCancel:
		msg = &PairDeviceCancel{}
	case MessagePairDeviceCanceled:
		msg = &PairDeviceCanceled{}
	case MessageJoinKeyRateLimit:
		msg = &JoinKeyRateLimit{}
	case MessageCreatePublicRoom:
		msg = &CreatePublicRoom{}
	case MessagePublicRoomCreated:
		msg = &PublicRoomCreated{}
	case MessageJoinPublicRoom:
		msg = &JoinPublicRoom{}
	case MessagePublicRoomIDInvalid:
		msg = &PublicRoomIDInvalid{}
	case MessageLeavePublicRoom:
		msg = &LeavePublicRoom{}
	case MessagePublicRoomLeft:
		msg = &PublicRoomLeft{}
	case MessageSignal:
		msg = &Signal{}
	case MessageWSChunk:
		msg = &WSChunk{}
	case MessageRequest:
		msg = &Request{}
	case MessageFilesTransferResponse:
		msg = &FilesTransferResponse{}
	case MessageHeader:
		msg = &FileHeader{}
	case MessagePartition:
		msg = &Partition{}
	case MessagePartitionReceived:
		msg = &PartitionReceived{}
	case MessageProgress:
		msg = &Progress{}
	case MessageFileTransferComplete:
		msg = &FileTransferComplete{}
	case MessageMessageTransferComplete:
		msg = &MessageTransferComplete{}
	case MessageText:
		msg = &Text{}
	case MessageDisplayNameChanged:
		msg = &DisplayNameChanged{}
	case MessagePing:
		msg = &Ping{}
	case MessageDisconnect:
		msg = &Disconnect{}
	default:
		return nil, nil
	}

	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return msg, nil
}
