## ADDED Requirements

### Requirement: File Transfer Initiation
The client MUST initiate file transfers by sending a `request` message to the target peer over the WebRTC data channel.

#### Scenario: Send file request
- **WHEN** the user selects a peer and one or more files to send
- **THEN** the client sends a `request` message containing `header` (file name, MIME type, size array), `totalSize`, and optional `thumbnailDataUrl`

#### Scenario: Accept file transfer
- **WHEN** the recipient accepts the file transfer request
- **THEN** the client receives a `files-transfer-response` message with `accepted: true`

#### Scenario: Reject file transfer
- **WHEN** the recipient rejects the file transfer request
- **THEN** the client receives a `files-transfer-response` message with `accepted: false` and a `reason`

### Requirement: Binary File Chunking
The client MUST split files into 64KB chunks and transfer them over the ordered WebRTC data channel.

#### Scenario: Chunk file into 64KB blocks
- **WHEN** the user initiates a file transfer
- **THEN** the client reads the file and splits it into 64KB binary chunks
- **AND** sends each chunk as a raw `ArrayBuffer` over the data channel

#### Scenario: Send file header
- **WHEN** the client begins transferring a file
- **THEN** it sends a `header` message containing `size`, `name`, and `mime` for the file

#### Scenario: Partition-level ACK
- **WHEN** the client has sent 1MB of data (one partition)
- **THEN** it sends a `partition` message with the current `offset`
- **AND** waits for a `partition-received` ACK from the recipient before continuing

### Requirement: Transfer Progress
The client MUST track and report file transfer progress.

#### Scenario: Report progress updates
- **WHEN** a file transfer is in progress
- **THEN** the recipient sends `progress` messages with a float value between 0 and 1
- **AND** the sender receives these progress updates and surfaces them to the UI

#### Scenario: Transfer completion
- **WHEN** a file transfer completes successfully
- **THEN** the recipient sends a `file-transfer-complete` message
- **AND** the sender sends a `message-transfer-complete` message back

### Requirement: Text Transfer
The client MUST support transferring text strings to peers.

#### Scenario: Send text to peer
- **WHEN** the user sends text to a peer
- **THEN** the client base64-encodes the UTF-8 text (`btoa(unescape(encodeURIComponent(text)))`)
- **AND** sends a `text` message with the encoded `text` field

#### Scenario: Receive text from peer
- **WHEN** the client receives a `text` message
- **THEN** it base64-decodes the text and displays it to the user
