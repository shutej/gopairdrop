## ADDED Requirements

### Requirement: WebSocket Connection
The client MUST establish a WebSocket connection to the PairDrop server with the required query parameters (`webrtc_supported`, `peer_id`, `peer_id_hash`).

#### Scenario: Connect to pairdrop.net
- **WHEN** the user runs `gopairdrop` or `gopairdrop --send file.txt`
- **THEN** the client connects to `wss://pairdrop.net/server?webrtc_supported=true&peer_id=<uuid>&peer_id_hash=<sha3-512>`

#### Scenario: Receive ws-config
- **WHEN** the WebSocket connection is established
- **THEN** the server sends a `ws-config` message containing `rtcConfig` (STUN/TURN servers) and `wsFallback` flag

#### Scenario: Receive display-name
- **WHEN** the connection is fully initialized
- **THEN** the server sends a `display-name` message containing the auto-generated `displayName`, `deviceName`, `peerId`, and `peerIdHash`

#### Scenario: Handle ping/pong keep-alive
- **WHEN** the server sends `ping` messages (every 1 second)
- **THEN** the client responds with `pong` messages
- **AND** if 10 consecutive pongs are missed, the client considers the connection dead and reconnects

### Requirement: Device Discovery via IP Room
The client MUST join the IP-based room to discover peers on the same local network.

#### Scenario: Join IP room
- **WHEN** the client connects to the server
- **THEN** it sends a `join-ip-room` message

#### Scenario: Receive peer-joined notification
- **WHEN** a new peer joins the IP room
- **THEN** the client receives a `peer-joined` message containing the peer's `id`, `name` (displayName, deviceName), and `rtcSupported` flag

#### Scenario: Receive existing peers list
- **WHEN** the client joins the IP room
- **THEN** the server sends a `peers` message listing all currently connected peers

#### Scenario: Handle peer disconnection
- **WHEN** a peer leaves the IP room or disconnects
- **THEN** the client receives a `peer-left` message with the peer's `peerId`

### Requirement: Room Management
The client MUST support three room types: IP rooms (local network), secret rooms (paired devices), and public rooms (5-character codes).

#### Scenario: Create public room
- **WHEN** the user requests to create a public room
- **THEN** the client sends a `create-public-room` message
- **AND** receives a `public-room-created` message with a 5-character alphanumeric `roomId`

#### Scenario: Join public room
- **WHEN** the user provides a 5-character public room code
- **THEN** the client sends a `join-public-room` message with the `publicRoomId`
- **AND** if the room is invalid, receives a `public-room-id-invalid` message

#### Scenario: Leave public room
- **WHEN** the user leaves a public room or the client disconnects
- **THEN** the client sends a `leave-public-room` message
- **AND** receives a `public-room-left` confirmation

#### Scenario: Pair device - initiate
- **WHEN** the user initiates device pairing
- **THEN** the client sends a `pair-device-initiate` message
- **AND** receives a `pair-device-initiated` message containing a `roomSecret` (256-char) and `pairKey` (6-digit code)

#### Scenario: Pair device - join
- **WHEN** the user enters a 6-digit pairing code
- **THEN** the client sends a `pair-device-join` message with the `pairKey`
- **AND** if valid, receives a `pair-device-joined` message with the creator's `roomSecret` and `peerId`
- **AND** if invalid, receives a `pair-device-join-key-invalid` message

#### Scenario: Pair device - cancel
- **WHEN** either peer cancels pairing
- **THEN** the client sends a `pair-device-cancel` message
- **AND** receives a `pair-device-canceled` message

### Requirement: WebRTC Signaling Relay
The client MUST relay WebRTC signaling messages (SDP offer/answer, ICE candidates) through the WebSocket connection.

#### Scenario: Send SDP offer
- **WHEN** the client creates a WebRTC offer for a peer
- **THEN** it sends a `signal` message via WebSocket with `to`, `roomType`, `roomId`, and `sdp` fields

#### Scenario: Receive SDP answer
- **WHEN** the server relays an SDP answer from a remote peer
- **THEN** the client receives a `signal` message with `sender` (peer info) and `sdp` fields

#### Scenario: Send ICE candidate
- **WHEN** the client gathers an ICE candidate
- **THEN** it sends a `signal` message via WebSocket with `to`, `roomType`, `roomId`, and `ice` fields

#### Scenario: Receive ICE candidate
- **WHEN** the server relays an ICE candidate from a remote peer
- **THEN** the client receives a `signal` message with `sender` and `ice` fields
