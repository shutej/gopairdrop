package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Popover is any component that can be displayed as a popover overlay.
type Popover interface {
	Update(tea.Msg) tea.Cmd
	View() string
}

// popoverWrapper adapts a *PublicRoom to the Popover interface.
type popoverWrapper struct {
	pr *PublicRoom
}

func (pw *popoverWrapper) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	pw.pr, cmd = pw.pr.Update(msg)
	return cmd
}

func (pw *popoverWrapper) View() string {
	return pw.pr.View()
}

// App is the main Bubbletea V2 model.
type App struct {
	// Peer state.
	peers        []Peer
	selectedPeer int

	// UI state machine.
	state         State
	previousState State // for returning from interrupting dialogs

	// Message log.
	messageLog []Message
	viewport   viewport.Model

	// Legacy transfer state (for backward compat with existing view).
	transfer *TransferState
	pairing  *PairingState

	// Public room.
	publicRoomMode PublicRoomMode
	publicRoomCode string
	publicRoom     *PublicRoom

	// Connection info.
	connectionStatus ConnectionStatus
	selfDisplayName  string
	selfDeviceName   string
	statusLine       StatusLineState

	// Popover stack (generalized overlay system).
	popovers []Popover

	// Backward compat fields used by tests.
	popoverVisible bool
	roomPopover    *PublicRoom

	// New components.
	filePicker       *FilePicker
	transferRequest  *TransferRequest
	transferProgress *TransferProgress
	transferComplete *TransferComplete
	textSend         *TextSend
	textReceive      *TextReceive
	devicePairing    *DevicePairing
	pairedDevices    *PairedDevices

	// Infrastructure.
	theme        Theme
	focusManager *FocusManager
	toast        *Toast
	helpFooter   *HelpFooter

	// Layout.
	width     int
	height    int
	ready     bool
	input     string
	showInput bool

	// Cross-goroutine messaging.
	msgCh chan tea.Msg

	// Callbacks for outgoing protocol actions (set by main.go).
	OnSendFiles         func(peerID string, paths []string)
	OnSendText          func(peerID string, text string)
	OnAcceptTransfer    func(peerID string)
	OnRejectTransfer    func(peerID string)
	OnCancelTransfer    func(peerID string)
	OnPairInitiate      func()
	OnPairJoin          func(pairKey string)
	OnPairCancel        func(pairKey string)
	OnCreateRoom        func()
	OnJoinRoom          func(roomCode string)
	OnLeaveRoom         func()
	OnChangeDisplayName func(name string)

	// URL generation callbacks (set by main.go to avoid hardcoding server URLs).
	PairingURLFunc func(pairKey string) string
	RoomURLFunc    func(roomCode string) string
}

// NewApp creates a new App.
func NewApp() *App {
	vp := viewport.New()
	vp.SoftWrap = true

	theme := DefaultTheme()
	toast := NewToast()
	toast.SetTheme(theme)
	helpFooter := NewHelpFooter()
	helpFooter.SetTheme(theme)

	return &App{
		peers:            make([]Peer, 0),
		messageLog:       make([]Message, 0),
		viewport:         vp,
		connectionStatus: StatusDisconnected,
		state:            StatePeerList,
		statusLine: StatusLineState{
			Connection: StatusDisconnected,
			Discovery:  DiscoveryNone,
		},
		theme:        theme,
		focusManager: NewFocusManager(),
		toast:        toast,
		helpFooter:   helpFooter,
		msgCh:        make(chan tea.Msg, 64),
	}
}

// Init implements tea.Model.
func (a *App) Init() tea.Cmd {
	return a.msgReader()
}

// Update implements tea.Model.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Drain all pending messages from the channel first.
	for {
		select {
		case m := <-a.msgCh:
			a.handleChannelMsg(m)
		default:
			goto main_switch
		}
	}
main_switch:
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.ready = true
		a.viewport.SetWidth(msg.Width)
		a.viewport.SetHeight(msg.Height - 4)
		a.helpFooter.SetWidth(msg.Width)
		if a.publicRoom != nil {
			a.publicRoom.width = msg.Width
			a.publicRoom.height = msg.Height
		}
		return a, nil

	case tea.MouseClickMsg:
		return a.handleMouse(msg)

	case tea.KeyPressMsg:
		// Handle esc for popover before delegation.
		if a.popoverVisible && msg.String() == "esc" {
			a.hideRoomPopover()
			return a, nil
		}
		// Delegate to popover if visible (legacy path).
		if a.popoverVisible && a.roomPopover != nil {
			var cmd tea.Cmd
			a.roomPopover, cmd = a.roomPopover.Update(msg)
			return a, cmd
		}
		// Delegate to generalized popover stack.
		if len(a.popovers) > 0 {
			if msg.String() == "esc" {
				a.popPopover()
				return a, nil
			}
			top := a.popovers[len(a.popovers)-1]
			cmd := top.Update(msg)
			return a, cmd
		}
		// Delegate to active component by state.
		return a.handleKeyByState(msg)

	case PublicRoomMsg:
		return a.handlePublicRoomMsg(msg), a.msgReader()

	case DisplayNameMsg:
		a.statusLine.DisplayName = msg.DisplayName
		a.statusLine.DeviceName = msg.DeviceName
		a.selfDisplayName = msg.DisplayName
		a.selfDeviceName = msg.DeviceName
		return a, a.msgReader()

	case DisplayNameChangedMsg:
		a.statusLine.DisplayName = msg.DisplayName
		a.selfDisplayName = msg.DisplayName
		return a, a.msgReader()

	case ConnectionStatusMsg:
		a.SetConnectionStatus(msg.Status)
		return a, a.msgReader()

	case PeerJoinedMsg:
		a.AddPeer(msg.Peer)
		cmd := a.toast.Add(fmt.Sprintf("%s joined", msg.Peer.DisplayName), RolePeerJoined, 3*time.Second)
		return a, tea.Batch(a.msgReader(), cmd)

	case PeerLeftMsg:
		a.RemovePeer(msg.PeerID)
		return a, a.msgReader()

	case PeersMsg:
		a.peers = msg.Peers
		a.selectedPeer = 0
		return a, a.msgReader()

	// --- Transfer messages ---
	case TransferRequestMsg:
		return a.handleTransferRequest(msg)

	case TransferProgressMsg:
		return a.handleTransferProgressMsg(msg)

	case TransferCompleteMsg:
		return a.handleTransferCompleteMsg(msg)

	case TransferFailedMsg:
		return a.handleTransferFailed(msg)

	// --- Text messages ---
	case TextReceivedMsg:
		return a.handleTextReceived(msg)

	case TextSentMsg:
		cmd := a.toast.Add("Text sent", RoleInfo, 3*time.Second)
		return a, tea.Batch(a.msgReader(), cmd)

	// --- Pairing messages ---
	case PairingInitiatedMsg:
		return a.handlePairingInitiated(msg)

	case PairingJoinedMsg:
		return a.handlePairingJoined(msg)

	case PairingFailedMsg:
		if a.devicePairing != nil {
			a.devicePairing.SetError(msg.Reason)
		}
		return a, a.msgReader()

	case PairingCanceledMsg:
		a.state = StatePeerList
		a.devicePairing = nil
		return a, a.msgReader()

	case PairingRateLimitMsg:
		if a.devicePairing != nil {
			a.devicePairing.SetError("Too many attempts. Try again later.")
		}
		return a, a.msgReader()

	// --- Outgoing actions (from TUI components to protocol layer) ---
	case SendFilesMsg:
		if a.OnSendFiles != nil {
			a.OnSendFiles(msg.PeerID, msg.Paths)
		}
		return a, a.msgReader()

	case SendTextMsg:
		if a.OnSendText != nil {
			a.OnSendText(msg.PeerID, msg.Text)
		}
		return a, a.msgReader()

	case TransferResponseMsg:
		if msg.Accepted {
			if a.OnAcceptTransfer != nil {
				a.OnAcceptTransfer(msg.PeerID)
			}
		} else {
			if a.OnRejectTransfer != nil {
				a.OnRejectTransfer(msg.PeerID)
			}
		}
		return a, a.msgReader()

	// --- Toast ---
	case ToastExpiredMsg:
		a.toast.HandleExpired(msg.ID)
		return a, nil
	}

	return a, nil
}

// handleKeyByState delegates key events to the appropriate component.
func (a *App) handleKeyByState(msg tea.KeyPressMsg) (*App, tea.Cmd) {
	switch a.state {
	case StatePublicRoom:
		if a.publicRoom != nil {
			var cmd tea.Cmd
			a.publicRoom, cmd = a.publicRoom.Update(msg)
			return a, cmd
		}
		return a.handleKey(msg)

	case StateFilePicker:
		if a.filePicker != nil {
			a.filePicker, _ = a.filePicker.Update(msg)
			return a, nil
		}

	case StateTransferRequest:
		if a.transferRequest != nil {
			a.transferRequest, _ = a.transferRequest.Update(msg)
			return a, nil
		}

	case StateTransferProgress:
		if a.transferProgress != nil {
			a.transferProgress, _ = a.transferProgress.Update(msg)
			return a, nil
		}

	case StateTransferComplete:
		if a.transferComplete != nil {
			a.transferComplete, _ = a.transferComplete.Update(msg)
			return a, nil
		}

	case StateTextSend:
		if a.textSend != nil {
			var cmd tea.Cmd
			a.textSend, cmd = a.textSend.Update(msg)
			return a, cmd
		}

	case StateTextReceive:
		if a.textReceive != nil {
			a.textReceive, _ = a.textReceive.Update(msg)
			return a, nil
		}

	case StatePairing:
		if a.devicePairing != nil {
			a.devicePairing, _ = a.devicePairing.Update(msg)
			return a, nil
		}

	case StatePairedDevices:
		if a.pairedDevices != nil {
			a.pairedDevices, _ = a.pairedDevices.Update(msg)
			return a, nil
		}
	}

	return a.handleKey(msg)
}

// handleChannelMsg processes a message received from the internal channel during drain.
func (a *App) handleChannelMsg(m tea.Msg) {
	switch msg := m.(type) {
	case DisplayNameMsg:
		a.statusLine.DisplayName = msg.DisplayName
		a.statusLine.DeviceName = msg.DeviceName
		a.selfDisplayName = msg.DisplayName
		a.selfDeviceName = msg.DeviceName
	case DisplayNameChangedMsg:
		a.statusLine.DisplayName = msg.DisplayName
		a.selfDisplayName = msg.DisplayName
	case ConnectionStatusMsg:
		a.SetConnectionStatus(msg.Status)
	case PeerJoinedMsg:
		a.AddPeer(msg.Peer)
	case PeerLeftMsg:
		a.RemovePeer(msg.PeerID)
	case PeersMsg:
		a.peers = msg.Peers
		a.selectedPeer = 0
	case PublicRoomMsg:
		a.handlePublicRoomMsg(msg)
	}
}

// msgReader reads from the message channel and sends messages to the program.
func (a *App) msgReader() tea.Cmd {
	return func() tea.Msg {
		return <-a.msgCh
	}
}

func (a *App) handleKey(msg tea.KeyPressMsg) (*App, tea.Cmd) {
	// Display name edit mode takes priority.
	if a.statusLine.EditMode {
		switch msg.String() {
		case "enter":
			return a.handleDisplayNameEnter()
		case "esc":
			return a.handleDisplayNameEsc()
		default:
			if len(msg.String()) == 1 {
				a.input += msg.String()
				return a, nil
			}
		}
		return a, nil
	}

	switch msg.String() {
	case "ctrl+c", "q":
		return a, func() tea.Msg { return tea.Quit() }

	case "j":
		if !a.popoverVisible {
			a.showRoomPopover()
		}
		return a, nil

	case "t":
		// Send text to selected peer.
		if a.state == StatePeerList && len(a.peers) > 0 && a.selectedPeer < len(a.peers) {
			peer := a.peers[a.selectedPeer]
			a.openTextSend(peer.ID, peer.DisplayName)
		}
		return a, nil

	case "p":
		// Open device pairing.
		if a.state == StatePeerList {
			a.openDevicePairing()
		}
		return a, nil

	case "esc":
		if a.popoverVisible {
			a.hideRoomPopover()
			return a, nil
		}
		return a.handleEsc()

	case "up":
		if a.state == StatePeerList && len(a.peers) > 0 {
			a.selectedPeer = (a.selectedPeer - 1 + len(a.peers)) % len(a.peers)
		}
		return a, nil

	case "down":
		if a.state == StatePeerList && len(a.peers) > 0 {
			a.selectedPeer = (a.selectedPeer + 1) % len(a.peers)
		}
		return a, nil

	case "enter":
		return a.handleEnter()

	default:
		if a.showInput && len(msg.String()) == 1 {
			a.input += msg.String()
			return a, nil
		}
	}

	return a, nil
}

// handleMouse processes mouse click events.
func (a *App) handleMouse(msg tea.MouseClickMsg) (*App, tea.Cmd) {
	// If a popover is visible, ignore clicks.
	if a.popoverVisible || len(a.popovers) > 0 {
		return a, nil
	}

	// Check if click hit a peer row.
	// Peer list starts at row 2 (after status line + header).
	if a.state == StatePeerList && len(a.peers) > 0 {
		peerStartRow := 2
		clickedRow := msg.Y - peerStartRow
		if clickedRow >= 0 && clickedRow < len(a.peers) {
			a.selectedPeer = clickedRow
			peer := a.peers[a.selectedPeer]
			a.addMessage(RoleInfo, "Selected peer: %s (%s)", peer.DisplayName, peer.DeviceName)
			return a, nil
		}

		// Check if click is on [JOIN...] area in status line.
		statusLine := a.viewStatusLine()
		joinIdx := strings.Index(statusLine, "[JOIN...]")
		if joinIdx >= 0 && msg.Y == 0 && msg.X >= joinIdx && msg.X < joinIdx+9 {
			a.showRoomPopover()
			return a, nil
		}
	}

	return a, nil
}

// handleDisplayNameEdit handles keys when in display name edit mode.
func (a *App) handleDisplayNameEdit(msg tea.KeyPressMsg) (*App, tea.Cmd) {
	return a, nil // handled inline in handleKey
}

// handleDisplayNameEnter confirms the display name edit.
func (a *App) handleDisplayNameEnter() (*App, tea.Cmd) {
	newName := strings.TrimSpace(a.input)
	if newName == "" {
		a.addMessage(RoleError, "Display name cannot be empty")
		a.input = ""
		a.statusLine.EditMode = false
		return a, nil
	}
	a.statusLine.DisplayName = newName
	a.selfDisplayName = newName
	a.input = ""
	a.statusLine.EditMode = false
	return a, nil
}

// handleDisplayNameEsc cancels the display name edit.
func (a *App) handleDisplayNameEsc() (*App, tea.Cmd) {
	a.input = ""
	a.statusLine.EditMode = false
	return a, nil
}

func (a *App) handleEnter() (*App, tea.Cmd) {
	switch a.state {
	case StatePeerList:
		if len(a.peers) > 0 && a.selectedPeer < len(a.peers) {
			peer := a.peers[a.selectedPeer]
			a.openFilePicker(peer.ID, peer.DisplayName)
		}
	case StatePublicRoom:
		if a.publicRoomCode != "" {
			a.addMessage(RoleInfo, "Joining room: %s", a.publicRoomCode)
			a.publicRoomCode = ""
			a.showInput = false
		}
	}
	return a, nil
}

func (a *App) handleEsc() (*App, tea.Cmd) {
	if a.showInput {
		a.input = ""
		a.showInput = false
		return a, nil
	}
	a.state = StatePeerList
	return a, nil
}

// --- Component openers ---

func (a *App) openFilePicker(peerID, peerName string) {
	fp := NewFilePicker(a.theme, peerID, peerName)
	fp.OnSelect = func(paths []string) {
		a.addMessage(RoleInfo, "Sending %d file(s) to %s", len(paths), peerName)
		a.filePicker = nil
		a.state = StatePeerList
		a.Send(SendFilesMsg{PeerID: peerID, Paths: paths})
	}
	fp.OnCancel = func() {
		a.filePicker = nil
		a.state = StatePeerList
	}
	a.filePicker = fp
	a.state = StateFilePicker
}

func (a *App) openTextSend(peerID, peerName string) {
	ts := NewTextSend(a.theme, peerID, peerName)
	ts.OnSend = func(text string) {
		a.addMessage(RoleInfo, "Sending text to %s", peerName)
		a.textSend = nil
		a.state = StatePeerList
		a.Send(SendTextMsg{PeerID: peerID, Text: text})
	}
	ts.OnCancel = func() {
		a.textSend = nil
		a.state = StatePeerList
	}
	a.textSend = ts
	a.state = StateTextSend
}

func (a *App) openDevicePairing() {
	dp := NewDevicePairing(a.theme)
	dp.PairingURL = a.PairingURLFunc
	dp.OnCancel = func() {
		if a.OnPairCancel != nil && a.devicePairing != nil && a.devicePairing.pairKey != "" {
			a.OnPairCancel(a.devicePairing.pairKey)
		}
		a.devicePairing = nil
		a.state = StatePeerList
	}
	dp.OnJoin = func(pairKey string) {
		a.addMessage(RoleInfo, "Joining pair: %s", pairKey)
		if a.OnPairJoin != nil {
			a.OnPairJoin(pairKey)
		}
	}
	dp.OnInitiate = func() {
		a.addMessage(RoleInfo, "Initiating pairing...")
		if a.OnPairInitiate != nil {
			a.OnPairInitiate()
		}
	}
	a.devicePairing = dp
	a.state = StatePairing

	// Auto-initiate pairing when opening the dialog.
	if a.OnPairInitiate != nil {
		a.OnPairInitiate()
	}
}

// --- Transfer handlers ---

func (a *App) handleTransferRequest(msg TransferRequestMsg) (*App, tea.Cmd) {
	a.previousState = a.state
	tr := NewTransferRequest(a.theme, msg.PeerName, msg.Files, msg.TotalSize)
	tr.OnAccept = func() {
		a.transferRequest = nil
		tp := NewTransferProgress(a.theme, msg.PeerName, DirRecv, msg.Files, msg.TotalSize)
		tp.OnCancel = func() {
			a.transferProgress = nil
			a.state = StatePeerList
		}
		a.transferProgress = tp
		a.state = StateTransferProgress
		a.Send(TransferResponseMsg{PeerID: msg.PeerID, Accepted: true})
	}
	tr.OnReject = func() {
		a.transferRequest = nil
		a.state = a.previousState
		a.Send(TransferResponseMsg{PeerID: msg.PeerID, Accepted: false})
	}
	a.transferRequest = tr
	a.state = StateTransferRequest
	return a, a.msgReader()
}

func (a *App) handleTransferProgressMsg(msg TransferProgressMsg) (*App, tea.Cmd) {
	if a.transferProgress != nil {
		a.transferProgress.SetProgress(msg.FileIndex, msg.Progress, msg.BytesDone)
	}
	if a.transfer != nil {
		if a.transfer.Direction == DirSend {
			a.transfer.BytesSent = msg.BytesDone
		} else {
			a.transfer.BytesRecv = msg.BytesDone
		}
	}
	return a, a.msgReader()
}

func (a *App) handleTransferCompleteMsg(msg TransferCompleteMsg) (*App, tea.Cmd) {
	if a.transferProgress != nil {
		a.transferProgress.SetComplete()
	}
	tc := NewTransferComplete(a.theme, msg.Direction, msg.PeerName, msg.Files, msg.SaveDir)
	tc.OnClose = func() {
		a.transferComplete = nil
		a.state = StatePeerList
	}
	tc.OnOpenDir = func(path string) {
		a.addMessage(RoleInfo, "Open folder: %s", path)
		a.transferComplete = nil
		a.state = StatePeerList
	}
	a.transferComplete = tc
	a.transferProgress = nil
	a.state = StateTransferComplete
	cmd := a.toast.Add("Transfer complete!", RoleTransfer, 5*time.Second)
	return a, tea.Batch(a.msgReader(), cmd)
}

func (a *App) handleTransferFailed(msg TransferFailedMsg) (*App, tea.Cmd) {
	if a.transferProgress != nil {
		a.transferProgress.SetFailed(msg.Error)
	}
	a.addMessage(RoleError, "Transfer failed: %s", msg.Error)
	cmd := a.toast.Add("Transfer failed", RoleError, 5*time.Second)
	return a, tea.Batch(a.msgReader(), cmd)
}

// --- Text handlers ---

func (a *App) handleTextReceived(msg TextReceivedMsg) (*App, tea.Cmd) {
	peerName := msg.PeerName
	if peerName == "" {
		peerName = a.resolvePeerName(msg.PeerID)
	}
	a.previousState = a.state
	tr := NewTextReceive(a.theme, peerName, msg.Text)
	tr.OnClose = func() {
		a.textReceive = nil
		a.state = a.previousState
	}
	tr.OnCopy = func(text string) {
		a.addMessage(RoleInfo, "Text copied to clipboard")
	}
	a.textReceive = tr
	a.state = StateTextReceive
	cmd := a.toast.Add(fmt.Sprintf("Message from %s", peerName), RoleInfo, 3*time.Second)
	return a, tea.Batch(a.msgReader(), cmd)
}

// --- Pairing handlers ---

func (a *App) handlePairingInitiated(msg PairingInitiatedMsg) (*App, tea.Cmd) {
	if a.devicePairing != nil {
		a.devicePairing.SetInitiated(msg.PairKey, msg.RoomSecret)
	}
	return a, a.msgReader()
}

func (a *App) handlePairingJoined(msg PairingJoinedMsg) (*App, tea.Cmd) {
	a.devicePairing = nil
	a.state = StatePeerList
	a.addMessage(RoleInfo, "Device paired successfully")
	cmd := a.toast.Add("Device paired!", RolePeerJoined, 5*time.Second)
	return a, tea.Batch(a.msgReader(), cmd)
}

// --- Popover stack ---

func (a *App) pushPopover(p Popover) {
	a.popovers = append(a.popovers, p)
}

func (a *App) popPopover() {
	if len(a.popovers) > 0 {
		a.popovers = a.popovers[:len(a.popovers)-1]
	}
}

// --- Public room popover (backward compat) ---

// showRoomPopover opens the public room popover overlay.
func (a *App) showRoomPopover() {
	if a.roomPopover == nil {
		a.roomPopover = NewPublicRoom(a.theme)
		a.roomPopover.RoomURL = a.RoomURLFunc
	}
	a.roomPopover.OnClose = func() {
		a.popoverVisible = false
	}
	a.roomPopover.OnLeave = func() {
		a.popoverVisible = false
		a.statusLine.PublicRoomCode = ""
		a.statusLine.Discovery = DiscoveryIP
		if a.OnLeaveRoom != nil {
			a.OnLeaveRoom()
		}
	}
	a.roomPopover.OnJoin = func(roomCode string) {
		a.statusLine.PublicRoomCode = roomCode
		a.statusLine.Discovery = DiscoveryPublicRoom
		if a.OnJoinRoom != nil {
			a.OnJoinRoom(roomCode)
		}
	}
	a.roomPopover.SetJoinMode()
	// Restore room code if already in a room.
	if a.statusLine.PublicRoomCode != "" {
		a.roomPopover.SetRoomCode(a.statusLine.PublicRoomCode)
	}
	a.popoverVisible = true
}

// hideRoomPopover closes the public room popover overlay.
func (a *App) hideRoomPopover() {
	a.popoverVisible = false
}

// --- Public API ---

// handlePublicRoomMsg routes public room events from the client.
func (a *App) handlePublicRoomMsg(msg PublicRoomMsg) *App {
	if msg.RoomCreated != nil {
		a.statusLine.PublicRoomCode = msg.RoomCreated.RoomCode
		a.statusLine.Discovery = DiscoveryPublicRoom
		if a.publicRoom != nil {
			a.publicRoom.SetRoomCode(msg.RoomCreated.RoomCode)
		}
		if a.roomPopover != nil {
			a.roomPopover.SetRoomCode(msg.RoomCreated.RoomCode)
		}
		a.addMessage(RoleInfo, "Public room created: %s", msg.RoomCreated.RoomCode)
	}
	if msg.RoomJoined != nil {
		a.statusLine.PublicRoomCode = msg.RoomJoined.RoomCode
		a.statusLine.Discovery = DiscoveryPublicRoom
		if a.publicRoom != nil {
			a.publicRoom.SetRoomCode(msg.RoomJoined.RoomCode)
		}
		if a.roomPopover != nil {
			a.roomPopover.SetRoomCode(msg.RoomJoined.RoomCode)
		}
		a.addMessage(RoleInfo, "Joined room: %s", msg.RoomJoined.RoomCode)
	}
	if msg.RoomLeft != nil {
		a.statusLine.PublicRoomCode = ""
		a.statusLine.Discovery = DiscoveryIP
		if a.publicRoom != nil {
			a.publicRoom.SetJoinMode()
		}
		a.addMessage(RoleSystem, "Left the room")
	}
	if msg.RoomIDInvalid != nil {
		a.addMessage(RoleError, "Invalid room code: %s", msg.RoomIDInvalid.RoomCode)
	}
	return a
}

// AddPeer adds a discovered peer to the list.
func (a *App) AddPeer(peer Peer) {
	a.peers = append(a.peers, peer)
}

// resolvePeerName looks up a peer's display name by ID. Falls back to "A peer".
func (a *App) resolvePeerName(peerID string) string {
	for _, p := range a.peers {
		if p.ID == peerID {
			return p.DisplayName
		}
	}
	return "A peer"
}

// RemovePeer removes a peer from the list.
func (a *App) RemovePeer(id string) {
	for i, p := range a.peers {
		if p.ID == id {
			a.peers = append(a.peers[:i], a.peers[i+1:]...)
			if a.selectedPeer >= len(a.peers) {
				a.selectedPeer = len(a.peers) - 1
			}
			break
		}
	}
}

// SetConnectionStatus updates the connection status.
func (a *App) SetConnectionStatus(status ConnectionStatus) {
	a.connectionStatus = status
	a.statusLine.Connection = status
}

// SetTransfer sets the active transfer state.
func (a *App) SetTransfer(t *TransferState) {
	a.transfer = t
	a.state = StateTransferProgress
}

// SetPairing sets the current pairing state.
func (a *App) SetPairing(p *PairingState) {
	a.pairing = p
	a.state = StatePairing
}

// SetPublicRoomMode sets the public room mode.
func (a *App) SetPublicRoomMode(mode PublicRoomMode, code string) {
	a.publicRoomMode = mode
	a.publicRoomCode = code
	a.statusLine.PublicRoomCode = code
	a.statusLine.Discovery = DiscoveryPublicRoom
	a.state = StatePublicRoom

	if a.publicRoom == nil {
		a.publicRoom = NewPublicRoom(a.theme)
		a.publicRoom.RoomURL = a.RoomURLFunc
		a.publicRoom.OnClose = func() {
			a.state = StatePeerList
			a.publicRoom = nil
		}
		a.publicRoom.OnLeave = func() {
			a.state = StatePeerList
			a.publicRoom = nil
		}
		a.publicRoom.OnJoin = func(roomCode string) {
			a.addMessage(RoleInfo, "Joining room: %s", roomCode)
			a.publicRoomCode = roomCode
			a.statusLine.PublicRoomCode = roomCode
			a.publicRoom.SetJoinMode()
		}
	}

	if mode == ModeCreate {
		a.publicRoom.SetJoinMode()
	} else {
		a.publicRoom.SetJoinMode()
	}
}

// Send sends a bubbletea message to the App.
func (a *App) Send(msg tea.Msg) {
	select {
	case a.msgCh <- msg:
	default:
	}
}

// AddMessage adds a message to the log (exported).
func (a *App) AddMessage(role MessageRole, format string, args ...any) {
	a.addMessage(role, format, args...)
}

func (a *App) addMessage(role MessageRole, format string, args ...any) {
	msg := Message{
		Role: role,
		Text: fmt.Sprintf(format, args...),
		Time: time.Now().Format("15:04:05"),
	}
	a.messageLog = append(a.messageLog, msg)
	a.renderViewport()
}

func (a *App) renderViewport() {
	var sb strings.Builder
	for i, msg := range a.messageLog {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(a.renderMessage(msg))
	}
	a.viewport.SetContent(sb.String())
}

func (a *App) renderMessage(msg Message) string {
	style := lipgloss.NewStyle().Foreground(a.theme.roleColor(msg.Role))
	if msg.Role == RoleSystem {
		style = style.Italic(true)
	}
	return fmt.Sprintf("[%s] %s", msg.Time, style.Render(msg.Text))
}

// --- View ---

// View implements tea.Model.
func (a *App) View() tea.View {
	if !a.ready {
		return tea.NewView("Initializing...")
	}

	var content string

	switch a.state {
	case StatePeerList:
		content = a.viewPeerList()
	case StatePairing:
		if a.devicePairing != nil {
			content = a.viewStatusLine() + "\n" + a.devicePairing.View()
		} else {
			content = a.viewPairing()
		}
	case StatePublicRoom:
		if a.publicRoom != nil {
			content = a.publicRoom.View()
		} else {
			content = a.viewPublicRoom()
		}
	case StateFilePicker:
		if a.filePicker != nil {
			content = a.viewStatusLine() + "\n" + a.filePicker.View()
		} else {
			content = a.viewPeerList()
		}
	case StateTransferRequest:
		if a.transferRequest != nil {
			content = a.viewStatusLine() + "\n" + a.transferRequest.View()
		} else {
			content = a.viewPeerList()
		}
	case StateTransferProgress:
		if a.transferProgress != nil {
			content = a.viewStatusLine() + "\n" + a.transferProgress.View()
		} else {
			content = a.viewTransferProgress()
		}
	case StateTransferComplete:
		if a.transferComplete != nil {
			content = a.viewStatusLine() + "\n" + a.transferComplete.View()
		} else {
			content = a.viewPeerList()
		}
	case StateTextSend:
		if a.textSend != nil {
			content = a.viewStatusLine() + "\n" + a.textSend.View()
		} else {
			content = a.viewPeerList()
		}
	case StateTextReceive:
		if a.textReceive != nil {
			content = a.viewStatusLine() + "\n" + a.textReceive.View()
		} else {
			content = a.viewPeerList()
		}
	case StatePairedDevices:
		if a.pairedDevices != nil {
			content = a.viewStatusLine() + "\n" + a.pairedDevices.View()
		} else {
			content = a.viewPeerList()
		}
	default:
		content = a.viewPeerList()
	}

	// Render help footer.
	footer := a.helpFooter.View(a.state, a.popoverVisible)
	fullContent := content + "\n" + footer

	// Toast overlay.
	toastView := a.toast.View(a.width)
	if toastView != "" {
		fullContent += "\n" + toastView
	}

	// Popover overlay (legacy path).
	if a.popoverVisible && a.roomPopover != nil {
		popover := a.viewRoomPopover()
		fullContent = popover + "\n" + fullContent
	}

	// Generalized popover stack.
	if len(a.popovers) > 0 {
		top := a.popovers[len(a.popovers)-1]
		popover := a.viewGenericPopover(top)
		fullContent = popover + "\n" + fullContent
	}

	v := tea.NewView(fullContent)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// viewGenericPopover renders any Popover in a bordered box.
func (a *App) viewGenericPopover(p Popover) string {
	return a.theme.boxStyle(50).Render(p.View())
}

// viewStatusLine renders the single-line status bar.
func (a *App) viewStatusLine() string {
	displayName := a.statusLine.DisplayName
	if displayName == "" {
		displayName = "Unknown"
	}

	maxNameLen := 25
	if len(displayName) > maxNameLen {
		displayName = displayName[:maxNameLen-3] + "..."
	}

	var statusText string
	switch a.statusLine.Connection {
	case StatusConnected:
		statusText = "● Visible"
	case StatusConnecting:
		statusText = "○ Connecting..."
	case StatusReconnecting:
		statusText = "◌ Reconnecting..."
	default:
		statusText = "○ Disconnected"
	}

	var rightText string
	if a.statusLine.PublicRoomCode != "" {
		rightText = "Visible in room " + strings.ToUpper(a.statusLine.PublicRoomCode)
	} else if a.statusLine.Connection == StatusConnected {
		rightText = "[JOIN...]"
	}

	if a.statusLine.EditMode {
		rightText = fmt.Sprintf("> %s_", a.input)
	}

	return fmt.Sprintf("%s  %s  %s", displayName, statusText, rightText)
}

// viewRoomPopover renders the public room popover overlay.
func (a *App) viewRoomPopover() string {
	if a.roomPopover == nil {
		return ""
	}

	const popoverWidth = 50

	a.roomPopover.width = popoverWidth
	a.roomPopover.height = 20

	return a.theme.boxStyle(popoverWidth).Render(a.roomPopover.View())
}

func (a *App) viewPeerList() string {
	const contentWidth = 44
	var content strings.Builder

	content.WriteString(lipgloss.NewStyle().Bold(true).Render("Discovered Peers") + "\n\n")

	if len(a.peers) == 0 {
		content.WriteString("No peers discovered.\n")
		content.WriteString("Waiting for peers on the local network...\n")
	} else {
		for i, peer := range a.peers {
			content.WriteString(renderPeerLine(peer, i == a.selectedPeer))
			content.WriteString("\n")
		}
	}

	peerBox := a.theme.boxStyle(contentWidth).Render(content.String())
	return a.viewStatusLine() + "\n" + peerBox
}

func (a *App) viewPairing() string {
	const contentWidth = 44
	var content strings.Builder
	content.WriteString(lipgloss.NewStyle().Bold(true).Render("Pairing") + "\n\n")

	if a.pairing != nil {
		content.WriteString(fmt.Sprintf("Pair Code: %s\n\n", a.pairing.PairKey))
		content.WriteString("QR Code would be rendered here\n")
		content.WriteString("(ANSI color blocks for phone scanning)\n\n")
		content.WriteString("Share this code with the other device\n")
	}

	box := a.theme.boxStyle(contentWidth).Render(content.String())
	return a.viewStatusLine() + "\n" + box
}

func (a *App) viewPublicRoom() string {
	const contentWidth = 44
	var content strings.Builder
	content.WriteString(lipgloss.NewStyle().Bold(true).Render("Public Room") + "\n\n")

	if a.publicRoomMode == ModeCreate {
		content.WriteString("Creating public room...\n")
	} else {
		if a.publicRoomCode != "" {
			content.WriteString(fmt.Sprintf("Joining room: %s\n", a.publicRoomCode))
		} else {
			content.WriteString("Enter room code:\n")
			if a.showInput {
				content.WriteString(fmt.Sprintf("> %s_\n", a.input))
			}
		}
	}

	box := a.theme.boxStyle(contentWidth).Render(content.String())
	return a.viewStatusLine() + "\n" + box
}

func (a *App) viewTransferProgress() string {
	const contentWidth = 44
	var content strings.Builder
	content.WriteString(lipgloss.NewStyle().Bold(true).Render("File Transfer") + "\n\n")

	if a.transfer != nil {
		content.WriteString(fmt.Sprintf("Peer: %s%s\n", a.transfer.PeerName, dirSymbol(a.transfer.Direction)))
		content.WriteString(fmt.Sprintf("File: %s  %s\n", truncate(a.transfer.FileName, 28), sizeSuffix(a.transfer.TotalSize)))

		progress := float64(0)
		if a.transfer.TotalSize > 0 {
			sent := a.transfer.BytesSent
			if a.transfer.Direction == DirRecv {
				sent = a.transfer.BytesRecv
			}
			progress = float64(sent) / float64(a.transfer.TotalSize)
		}

		bar := renderProgressBar(progress)
		content.WriteString(fmt.Sprintf("%s %d%%\n", bar, int(progress*100)))

		switch a.transfer.Status {
		case StatusComplete:
			content.WriteString(lipgloss.NewStyle().Foreground(a.theme.Success).Render("✓ Transfer complete!") + "\n")
		case StatusFailed:
			content.WriteString(a.theme.ErrorStyle.Render("✗ Transfer failed") + "\n")
		}
	}

	box := a.theme.boxStyle(contentWidth).Render(content.String())
	return a.viewStatusLine() + "\n" + box
}

func (a *App) viewFooter() string {
	return "gopairdrop — Terminal UI for PairDrop"
}

// --- Helper functions ---

func renderPeerLine(peer Peer, selected bool) string {
	name := peer.DisplayName
	if name == "" {
		name = "Unknown"
	}
	device := peer.DeviceName

	prefix := "  "
	if selected {
		prefix = "▸ "
	}

	rtc := ""
	if peer.RTCSupported {
		rtc = " [WebRTC]"
	}

	badge := ""
	switch peer.RoomType {
	case "secret":
		badge = " 🔒"
	case "public":
		badge = " 🌐"
	}

	return fmt.Sprintf("%s%s (%s)%s%s", prefix, name, device, rtc, badge)
}

func padLine(line string, target int) string {
	if len(line) >= target {
		return line
	}
	return line + strings.Repeat(" ", target-len(line))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func sizeSuffix(bytes int64) string {
	switch {
	case bytes < 1024:
		return fmt.Sprintf("%dB", bytes)
	case bytes < 1024*1024:
		return fmt.Sprintf("%.1fKB", float64(bytes)/1024)
	case bytes < 1024*1024*1024:
		return fmt.Sprintf("%.1fMB", float64(bytes)/(1024*1024))
	default:
		return fmt.Sprintf("%.1fGB", float64(bytes)/(1024*1024*1024))
	}
}

func dirSymbol(d TransferDirection) string {
	if d == DirSend {
		return " →"
	}
	return " ←"
}

func renderProgressBar(progress float64) string {
	const width = 20
	filled := int(progress * width)
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	var sb strings.Builder
	sb.WriteString("├")
	for i := 0; i < filled; i++ {
		sb.WriteString("█")
	}
	for i := filled; i < width; i++ {
		sb.WriteString("░")
	}
	sb.WriteString("┤")
	return sb.String()
}
