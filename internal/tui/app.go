package tui

import (
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// maxMessageLog is the maximum number of messages retained in the log.
// Older messages are trimmed when this limit is exceeded.
const maxMessageLog = 500

// App is the main Bubbletea V2 model.
type App struct {
	// Peer list component.
	peerList *PeerList

	// UI state machine.
	state         State
	previousState State // for returning from interrupting dialogs

	// Message log.
	messageLog []Message
	viewport   viewport.Model

	// Public room.
	publicRoomMode PublicRoomMode
	publicRoomCode string

	// Connection info.
	connectionStatus ConnectionStatus
	selfDisplayName  string
	selfDeviceName   string
	statusLine       *StatusLine

	// Overlay stack manages popover dialogs.
	overlay Overlay

	// Backward compat: roomPopover is a reference to the PublicRoom dialog
	// when it is managed via the overlay stack.
	roomPopover *PublicRoom

	// New components.
	filePicker            *FilePicker
	transferRequest       *TransferRequest
	transferRequestPeerID string // peer ID for the active transfer request
	transferProgress      *TransferProgress
	transferComplete      *TransferComplete
	textSend              *TextSend
	textSendPeerID        string
	textSendPeerName      string
	textReceive           *TextReceive
	devicePairing         *DevicePairing
	pairedDevices         *PairedDevices
	renameDialog          *RenameDialog

	// Infrastructure.
	theme      Theme
	focus      FocusState
	toast      *Toast
	helpFooter *HelpFooter

	// Layout.
	width     int
	height    int
	ready     bool
	input     string
	showInput bool

	// Cross-goroutine messaging.
	msgCh       chan tea.Msg
	logger      *slog.Logger
	droppedMsgs atomic.Int64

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
	OnUnpairDevice      func(roomSecret string)
	OnToggleAutoAccept  func(roomSecret string, enabled bool)
	OnLoadPairedDevices func() []PairedDevice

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
		peerList:         NewPeerList(theme),
		messageLog:       make([]Message, 0),
		viewport:         vp,
		connectionStatus: StatusDisconnected,
		state:            StatePeerList,
		statusLine:       NewStatusLine(theme),
		theme:            theme,
		focus:            FocusPeerList,
		toast:            toast,
		helpFooter:       helpFooter,
		msgCh:            make(chan tea.Msg, 64),
		logger:           slog.Default(),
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
		statusHeight := lipgloss.Height(a.statusLine.Render(msg.Width))
		footerHeight := lipgloss.Height(a.helpFooter.View(a.state, a.overlay.HasDialogs()))
		toastHeight := 0
		if a.toast != nil && a.toast.text != "" {
			toastHeight = lipgloss.Height(a.toast.Render(msg.Width))
		}
		vpHeight := msg.Height - statusHeight - footerHeight - toastHeight
		if vpHeight < 1 {
			vpHeight = 1
		}
		a.viewport.SetHeight(vpHeight)
		a.helpFooter.SetWidth(msg.Width)
		// Forward window size to overlay dialogs.
		if a.overlay.HasDialogs() {
			_, _ = a.overlay.HandleMsg(msg)
		}
		if a.filePicker != nil {
			a.filePicker, _ = a.filePicker.Update(msg)
		}
		// Forward to huh-based components so forms can size themselves.
		if a.textSend != nil {
			a.textSend, _ = a.textSend.Update(msg)
		}
		if a.transferRequest != nil {
			a.transferRequest, _ = a.transferRequest.Update(msg)
		}
		if a.devicePairing != nil {
			a.devicePairing, _ = a.devicePairing.Update(msg)
		}
		if a.renameDialog != nil {
			a.renameDialog, _ = a.renameDialog.Update(msg)
		}
		return a, nil

	case tea.MouseClickMsg:
		return a.handleMouse(msg)

	case tea.KeyPressMsg:
		// Delegate to overlay stack if any dialogs are open.
		if a.overlay.HasDialogs() {
			action, cmd := a.overlay.HandleMsg(msg)
			app, actionCmd := a.handleOverlayAction(action)
			return app, tea.Batch(cmd, actionCmd)
		}
		// Delegate to active component by state.
		return a.handleKeyByState(msg)

	case PublicRoomMsg:
		app, cmd := a.handlePublicRoomMsg(msg)
		return app, tea.Batch(cmd, a.msgReader())

	case DisplayNameMsg:
		a.statusLine.SetDisplayName(msg.DisplayName)
		a.statusLine.SetDeviceName(msg.DeviceName)
		a.selfDisplayName = msg.DisplayName
		a.selfDeviceName = msg.DeviceName
		return a, a.msgReader()

	case DisplayNameChangedMsg:
		a.statusLine.SetDisplayName(msg.DisplayName)
		a.selfDisplayName = msg.DisplayName
		return a, a.msgReader()

	case ConnectionStatusMsg:
		a.SetConnectionStatus(msg.Status)
		return a, a.msgReader()

	case PeerJoinedMsg:
		a.peerList.AddPeer(msg.Peer)
		cmd := a.toast.SetMessage(fmt.Sprintf("%s joined", msg.Peer.DisplayName), ToastSuccess)
		return a, tea.Batch(a.msgReader(), cmd)

	case PeerLeftMsg:
		if msg.Disconnect {
			a.peerList.RemovePeerFromRoom(msg.PeerID, msg.RoomType)
		}
		return a, a.msgReader()

	case PeerDisplayNameChangedMsg:
		a.peerList.UpdatePeerDisplayName(msg.PeerID, msg.DisplayName)
		return a, a.msgReader()

	case PeersMsg:
		a.peerList.SetRoomPeers(msg.Peers, msg.RoomType, msg.RoomID)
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
		cmd := a.toast.SetMessage("Text sent", ToastInfo)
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
		cmd := a.toast.SetMessage(msg.Reason, ToastError)
		return a, tea.Batch(a.msgReader(), cmd)

	case PairingCanceledMsg:
		a.state = StatePeerList
		a.focus = FocusPeerList
		a.devicePairing = nil
		return a, a.msgReader()

	case PairingRateLimitMsg:
		if a.devicePairing != nil {
			a.devicePairing.SetError("Too many attempts. Try again later.")
		}
		cmd := a.toast.SetMessage("Too many pairing attempts. Try again later.", ToastWarning)
		return a, tea.Batch(a.msgReader(), cmd)

	// --- Paired device loading ---
	case PairedDevicesLoadedMsg:
		if a.pairedDevices != nil {
			a.pairedDevices.SetDevices(msg.Devices)
		}
		a.statusLine.SetHasPairedDevices(len(msg.Devices) > 0)
		return a, nil

	case HasPairedDevicesMsg:
		a.statusLine.SetHasPairedDevices(msg.Has)
		return a, nil

	// --- Outgoing actions (from TUI components to protocol layer) ---
	case SendFilesMsg:
		if a.OnSendFiles != nil {
			a.OnSendFiles(msg.PeerID, msg.Paths)
		}
		// Transition to transfer progress (sending, waiting for acceptance).
		peerName := a.resolvePeerName(msg.PeerID)
		tp := NewTransferProgress(a.theme)
		tp.SetDirection(true) // sending
		tp.SetPeerName(peerName)
		tp.SetOverallProgress(0, len(msg.Paths))
		a.transferProgress = tp
		a.state = StateTransferProgress
		a.focus = FocusDialog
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
		a.toast.HandleExpired(msg.Seq)
		return a, nil

	default:
		// Forward unhandled messages to active components that need them
		// for internal state management (e.g. readDirMsg, huh form messages).
		switch a.state {
		case StateFilePicker:
			if a.filePicker != nil {
				var cmd tea.Cmd
				a.filePicker, cmd = a.filePicker.Update(msg)
				return a, cmd
			}
		case StateTransferRequest:
			if a.transferRequest != nil {
				var cmd tea.Cmd
				a.transferRequest, cmd = a.transferRequest.Update(msg)
				return a, cmd
			}
		case StateTransferComplete:
			if a.transferComplete != nil {
				var cmd tea.Cmd
				a.transferComplete, cmd = a.transferComplete.Update(msg)
				return a, cmd
			}
		case StateTextSend:
			if a.textSend != nil {
				action, cmd := a.textSend.HandleMsg(msg)
				if action != nil {
					app, actionCmd := a.handleTextSendAction(action)
					return app, tea.Batch(cmd, actionCmd)
				}
				return a, cmd
			}
		case StatePairing:
			if a.devicePairing != nil {
				var cmd tea.Cmd
				a.devicePairing, cmd = a.devicePairing.Update(msg)
				return a, cmd
			}
		case StateRename:
			if a.renameDialog != nil {
				action, cmd := a.renameDialog.HandleMsg(msg)
				if action != nil {
					app, actionCmd := a.handleRenameAction(action)
					return app, tea.Batch(cmd, actionCmd)
				}
				return a, cmd
			}
		}
	}

	return a, nil
}

// handleKeyByState delegates key events to the appropriate component.
func (a *App) handleKeyByState(msg tea.KeyPressMsg) (*App, tea.Cmd) {
	switch a.state {
	case StateFilePicker:
		if a.filePicker != nil {
			if action, cmd := a.filePicker.HandleMsg(msg); action != nil {
				app, actionCmd := a.handleFilePickerAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, nil
		}

	case StateTransferRequest:
		if a.transferRequest != nil {
			if action, cmd := a.transferRequest.HandleMsg(msg); action != nil {
				app, actionCmd := a.handleTransferRequestAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, nil
		}

	case StateTransferProgress:
		if a.transferProgress != nil {
			if msg.String() == "esc" && a.OnCancelTransfer != nil {
				a.OnCancelTransfer("")
				a.transferProgress = nil
				a.state = StatePeerList
				a.focus = FocusPeerList
			}
			return a, nil
		}

	case StateTransferComplete:
		if a.transferComplete != nil {
			if action, cmd := a.transferComplete.HandleMsg(msg); action != nil {
				app, actionCmd := a.handleTransferCompleteAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, nil
		}

	case StateTextSend:
		if a.textSend != nil {
			action, cmd := a.textSend.HandleMsg(msg)
			if action != nil {
				app, actionCmd := a.handleTextSendAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, cmd
		}

	case StateTextReceive:
		if a.textReceive != nil {
			if action, cmd := a.textReceive.HandleMsg(msg); action != nil {
				app, actionCmd := a.handleTextReceiveAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, nil
		}

	case StatePairing:
		if a.devicePairing != nil {
			if action, cmd := a.devicePairing.HandleMsg(msg); action != nil {
				app, actionCmd := a.handleDevicePairingAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, nil
		}

	case StatePairedDevices:
		if a.pairedDevices != nil {
			if action, cmd := a.pairedDevices.HandleMsg(msg); action != nil {
				app, actionCmd := a.handlePairedDevicesAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, nil
		}

	case StateRename:
		if a.renameDialog != nil {
			action, cmd := a.renameDialog.HandleMsg(msg)
			if action != nil {
				app, actionCmd := a.handleRenameAction(action)
				return app, tea.Batch(cmd, actionCmd)
			}
			return a, cmd
		}
	}

	return a.handleKey(msg)
}

// handleChannelMsg processes a message received from the internal channel during drain.
func (a *App) handleChannelMsg(m tea.Msg) {
	switch msg := m.(type) {
	case DisplayNameMsg:
		a.statusLine.SetDisplayName(msg.DisplayName)
		a.statusLine.SetDeviceName(msg.DeviceName)
		a.selfDisplayName = msg.DisplayName
		a.selfDeviceName = msg.DeviceName
	case DisplayNameChangedMsg:
		a.statusLine.SetDisplayName(msg.DisplayName)
		a.selfDisplayName = msg.DisplayName
	case ConnectionStatusMsg:
		a.SetConnectionStatus(msg.Status)
	case PeerJoinedMsg:
		a.peerList.AddPeer(msg.Peer)
	case PeerLeftMsg:
		if msg.Disconnect {
			a.peerList.RemovePeerFromRoom(msg.PeerID, msg.RoomType)
		}
	case PeerDisplayNameChangedMsg:
		a.peerList.UpdatePeerDisplayName(msg.PeerID, msg.DisplayName)
	case PeersMsg:
		a.peerList.SetRoomPeers(msg.Peers, msg.RoomType, msg.RoomID)
	case PublicRoomMsg:
		_, _ = a.handlePublicRoomMsg(msg)
	case addMessageMsg:
		a.addMessage(msg.Role, msg.Format, msg.Args...)
	}
}

// msgReader reads from the message channel and sends messages to the program.
func (a *App) msgReader() tea.Cmd {
	return func() tea.Msg {
		return <-a.msgCh
	}
}

func (a *App) handleKey(msg tea.KeyPressMsg) (*App, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return a, func() tea.Msg { return tea.Quit() }

	case "n":
		// Open rename dialog.
		if a.state == StatePeerList && a.focus == FocusPeerList {
			cmd := a.openRename()
			return a, cmd
		}
		return a, nil

	case "j":
		if !a.overlay.HasDialogs() {
			return a, a.showRoomPopover()
		}
		return a, nil

	case "t":
		// Send text to selected peer.
		if a.state == StatePeerList && a.focus == FocusPeerList {
			if peer := a.peerList.SelectedPeer(); peer != nil {
				cmd := a.openTextSend(peer.ID, peer.DisplayName)
				return a, cmd
			}
		}
		return a, nil

	case "p":
		// Open device pairing dialog (QR code).
		if a.state == StatePeerList && a.focus == FocusPeerList {
			a.openDevicePairing()
		}
		return a, nil

	case "esc":
		if a.overlay.HasDialogs() {
			a.overlay.CloseFrontDialog()
			return a, nil
		}
		return a.handleEsc()

	case "up":
		if a.state == StatePeerList && a.focus == FocusPeerList {
			a.peerList.SelectPrev()
		}
		return a, nil

	case "down":
		if a.state == StatePeerList && a.focus == FocusPeerList {
			a.peerList.SelectNext()
		}
		return a, nil

	case "enter":
		if a.focus == FocusPeerList {
			return a.handleEnter()
		}
		return a, nil

	default:
		if a.showInput && len(msg.String()) == 1 {
			a.input += msg.String()
			return a, nil
		}
	}

	return a, nil
}

// handleMouse processes mouse click events by routing to the appropriate
// component based on the current state. Each component implements
// MouseClickable and handles its own click logic.
func (a *App) handleMouse(msg tea.MouseClickMsg) (*App, tea.Cmd) {
	// Block mouse events when overlay is open.
	if a.overlay.HasDialogs() {
		return a, nil
	}

	// For dialog states, the component is rendered at Y=1 (after status line).
	// Translate coordinates to component-relative.
	compY := msg.Y - 1 // status line occupies row 0
	compX := msg.X

	switch a.state {
	case StatePeerList:
		return a.handleMousePeerList(msg)

	case StateFilePicker:
		if a.filePicker != nil {
			a.filePicker.HandleMouseClick(compX, compY)
		}

	case StateTransferRequest:
		// huh.Form handles interaction via keyboard.

	case StateTransferComplete:
		// TransferComplete uses huh.Form which handles mouse internally.

	case StateTextSend:
		// huh form handles mouse events internally.

	case StateTextReceive:
		// TextReceive uses huh.Form which handles interaction via keyboard.

	case StatePairing:
		// huh form handles mouse events internally.

	case StatePairedDevices:
		// bubbles/v2/list handles mouse events internally via Update.
	}

	return a, nil
}

// handleMousePeerList handles mouse clicks in the peer list state.
func (a *App) handleMousePeerList(msg tea.MouseClickMsg) (*App, tea.Cmd) {
	// Compute the starting row of peer entries dynamically from the
	// rendered layout rather than assuming a fixed offset.
	peerStartRow := lipgloss.Height(a.viewStatusLine()) + a.peerList.PeerStartOffset()
	a.peerList.HandleMouseClick(msg.Y - peerStartRow)

	return a, nil
}

func (a *App) handleEnter() (*App, tea.Cmd) {
	switch a.state {
	case StatePeerList:
		if peer := a.peerList.SelectedPeer(); peer != nil {
			cmd := a.openFilePicker(peer.ID, peer.DisplayName)
			return a, cmd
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
	a.focus = FocusPeerList
	return a, nil
}

// --- Component openers ---

func (a *App) openFilePicker(peerID, peerName string) tea.Cmd {
	fp := NewFilePicker(a.theme, peerID, peerName)
	a.filePicker = fp
	a.state = StateFilePicker
	a.focus = FocusDialog
	return fp.Init()
}

func (a *App) openTextSend(peerID, peerName string) tea.Cmd {
	ts := NewTextSend(a.theme, peerID, peerName)
	a.textSend = ts
	a.textSendPeerID = peerID
	a.textSendPeerName = peerName
	a.state = StateTextSend
	a.focus = FocusDialog
	return ts.Init()
}

func (a *App) openDevicePairing() {
	dp := NewDevicePairing(a.theme)
	dp.PairingURL = a.PairingURLFunc
	a.devicePairing = dp
	a.state = StatePairing
	a.focus = FocusDialog

	// Auto-initiate pairing when opening the dialog.
	if a.OnPairInitiate != nil {
		a.OnPairInitiate()
	}
}

func (a *App) openRename() tea.Cmd {
	rd := NewRenameDialog(a.theme)
	a.renameDialog = rd
	a.state = StateRename
	a.focus = FocusDialog
	return rd.Init()
}

func (a *App) openPairedDevices() tea.Cmd {
	pd := NewPairedDevices(a.theme, nil)
	a.pairedDevices = pd
	a.state = StatePairedDevices
	a.focus = FocusDialog

	if a.OnLoadPairedDevices == nil {
		return nil
	}
	loadFn := a.OnLoadPairedDevices
	return func() tea.Msg {
		return PairedDevicesLoadedMsg{Devices: loadFn()}
	}
}

// --- Transfer handlers ---

func (a *App) handleTransferRequest(msg TransferRequestMsg) (*App, tea.Cmd) {
	a.previousState = a.state
	tr := NewTransferRequest(a.theme, msg.PeerName, msg.Files, msg.TotalSize)
	a.transferRequest = tr
	a.transferRequestPeerID = msg.PeerID
	a.state = StateTransferRequest
	a.focus = FocusDialog
	return a, tea.Batch(a.msgReader(), tr.Init())
}

func (a *App) handleTransferProgressMsg(msg TransferProgressMsg) (*App, tea.Cmd) {
	if a.transferProgress != nil {
		a.transferProgress.UpdateProgress(msg.FileIndex, msg.FileName, msg.BytesDone, msg.TotalSize, msg.FileBytesDone, msg.FileTotalSize)
		a.transferProgress.SetOverallProgress(msg.FileIndex, msg.FileTotal)
	}
	return a, a.msgReader()
}

func (a *App) handleTransferCompleteMsg(msg TransferCompleteMsg) (*App, tea.Cmd) {
	if a.transferProgress != nil {
		a.transferProgress.SetComplete()
	}
	tc := NewTransferComplete(a.theme, msg.Direction, msg.PeerName, msg.Files, msg.SaveDir)
	a.transferComplete = tc
	a.transferProgress = nil
	a.state = StateTransferComplete
	a.focus = FocusDialog
	initCmd := tc.form.Init()
	toastCmd := a.toast.SetMessage("Transfer complete!", ToastSuccess)
	return a, tea.Batch(a.msgReader(), toastCmd, initCmd)
}

func (a *App) handleTransferFailed(msg TransferFailedMsg) (*App, tea.Cmd) {
	if a.transferProgress != nil {
		a.transferProgress.SetFailed(msg.Error)
	}
	a.transferProgress = nil
	a.state = StatePeerList
	a.focus = FocusPeerList
	a.addMessage(RoleError, "Transfer failed: %s", msg.Error)
	cmd := a.toast.SetMessage("Transfer failed", ToastError)
	return a, tea.Batch(a.msgReader(), cmd)
}

// --- Dialog action handlers ---

// handleFilePickerAction dispatches actions returned by FilePicker.HandleMsg.
func (a *App) handleFilePickerAction(action Action) (*App, tea.Cmd) {
	switch msg := action.(type) {
	case ActionFileSelected:
		peerID := a.filePicker.peerID
		a.filePicker = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
		a.Send(SendFilesMsg{PeerID: peerID, Paths: msg.Paths})
	case ActionClose:
		a.filePicker = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
	}
	return a, nil
}

// handleTransferRequestAction dispatches actions returned by TransferRequest.HandleMsg.
func (a *App) handleTransferRequestAction(action Action) (*App, tea.Cmd) {
	peerID := a.transferRequestPeerID
	switch action.(type) {
	case ActionAcceptTransfer:
		peerName := a.transferRequest.peerName
		files := a.transferRequest.files
		totalSize := a.transferRequest.totalSize
		a.transferRequest = nil
		a.transferRequestPeerID = ""
		tp := NewTransferProgress(a.theme)
		tp.SetDirection(false)
		tp.SetPeerName(peerName)
		tp.SetOverallProgress(0, len(files))
		if len(files) > 0 {
			tp.UpdateProgress(0, files[0].Name, 0, totalSize, 0, files[0].Size)
		}
		a.transferProgress = tp
		a.state = StateTransferProgress
		a.focus = FocusDialog
		a.Send(TransferResponseMsg{PeerID: peerID, Accepted: true})
	case ActionRejectTransfer:
		a.transferRequest = nil
		a.transferRequestPeerID = ""
		a.state = a.previousState
		a.focus = FocusPeerList
		a.Send(TransferResponseMsg{PeerID: peerID, Accepted: false})
	}
	return a, nil
}

// handleTransferCompleteAction dispatches actions returned by TransferComplete.HandleMsg.
func (a *App) handleTransferCompleteAction(action Action) (*App, tea.Cmd) {
	switch msg := action.(type) {
	case ActionClose:
		a.transferComplete = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
	case ActionOpenDir:
		a.addMessage(RoleInfo, "Open folder: %s", msg.Path)
		a.transferComplete = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
	}
	return a, nil
}

// handleTextSendAction dispatches actions returned by TextSend.HandleMsg.
func (a *App) handleTextSendAction(action Action) (*App, tea.Cmd) {
	switch msg := action.(type) {
	case ActionSendText:
		a.addMessage(RoleInfo, "Sending text to %s", a.textSendPeerName)
		peerID := a.textSendPeerID
		a.textSend = nil
		a.textSendPeerID = ""
		a.textSendPeerName = ""
		a.state = StatePeerList
		a.focus = FocusPeerList
		a.Send(SendTextMsg{PeerID: peerID, Text: msg.Text})
	case ActionClose:
		a.textSend = nil
		a.textSendPeerID = ""
		a.textSendPeerName = ""
		a.state = StatePeerList
		a.focus = FocusPeerList
	}
	return a, nil
}

// handleTextReceiveAction dispatches actions returned by TextReceive.HandleMsg.
func (a *App) handleTextReceiveAction(action Action) (*App, tea.Cmd) {
	switch action.(type) {
	case ActionClose:
		a.textReceive = nil
		a.state = a.previousState
		a.focus = FocusPeerList
	case ActionCopyText:
		a.addMessage(RoleInfo, "Text copied to clipboard")
	}
	return a, nil
}

// handleDevicePairingAction dispatches actions returned by DevicePairing.HandleMsg.
func (a *App) handleDevicePairingAction(action Action) (*App, tea.Cmd) {
	switch msg := action.(type) {
	case ActionClose:
		if a.OnPairCancel != nil && a.devicePairing != nil && a.devicePairing.pairKey != "" {
			a.OnPairCancel(a.devicePairing.pairKey)
		}
		a.devicePairing = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
	case ActionJoinPairing:
		a.addMessage(RoleInfo, "Joining pair: %s", msg.Key)
		if a.OnPairJoin != nil {
			a.OnPairJoin(msg.Key)
		}
	}
	return a, nil
}

// handleRenameAction dispatches actions returned by RenameDialog.HandleMsg.
func (a *App) handleRenameAction(action Action) (*App, tea.Cmd) {
	switch msg := action.(type) {
	case ActionSetDisplayName:
		a.statusLine.SetDisplayName(msg.Name)
		a.selfDisplayName = msg.Name
		if a.OnChangeDisplayName != nil {
			a.OnChangeDisplayName(msg.Name)
		}
		a.renameDialog = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
	case ActionClose:
		a.renameDialog = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
	}
	return a, nil
}

// handlePairedDevicesAction dispatches actions returned by PairedDevices.HandleMsg.
func (a *App) handlePairedDevicesAction(action Action) (*App, tea.Cmd) {
	switch msg := action.(type) {
	case ActionClose:
		a.pairedDevices = nil
		a.state = StatePeerList
		a.focus = FocusPeerList
	case ActionUnpair:
		if a.OnUnpairDevice != nil {
			a.OnUnpairDevice(msg.RoomSecret)
		}
		// Remove the device from the displayed list.
		if a.pairedDevices != nil {
			remaining := make([]PairedDevice, 0)
			for _, d := range a.pairedDevices.Devices() {
				if d.RoomSecret != msg.RoomSecret {
					remaining = append(remaining, d)
				}
			}
			a.pairedDevices.SetDevices(remaining)
		}
		cmd := a.toast.SetMessage("Device unpaired", ToastInfo)
		return a, cmd
	case ActionToggleAutoAccept:
		if a.OnToggleAutoAccept != nil {
			a.OnToggleAutoAccept(msg.RoomSecret, msg.Enabled)
		}
		state := "disabled"
		if msg.Enabled {
			state = "enabled"
		}
		a.addMessage(RoleInfo, "Auto-accept %s for device", state)
	case ActionInitiatePairing:
		// Transition from PairedDevices to DevicePairing dialog.
		a.pairedDevices = nil
		a.openDevicePairing()
	}
	return a, nil
}

// --- Text handlers ---

func (a *App) handleTextReceived(msg TextReceivedMsg) (*App, tea.Cmd) {
	peerName := msg.PeerName
	if peerName == "" {
		peerName = a.resolvePeerName(msg.PeerID)
	}
	a.previousState = a.state
	tr := NewTextReceive(a.theme, peerName, msg.Text)
	a.textReceive = tr
	a.state = StateTextReceive
	a.focus = FocusDialog
	cmd := a.toast.SetMessage(fmt.Sprintf("Message from %s", peerName), ToastInfo)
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
	a.focus = FocusPeerList
	a.addMessage(RoleInfo, "Device paired successfully")
	cmd := a.toast.SetMessage("Device paired!", ToastSuccess)
	return a, tea.Batch(a.msgReader(), cmd)
}

// --- Overlay helpers ---

// showRoomPopover opens the public room popover via the overlay stack.
// When not already in a room, it auto-creates one (matching PairDrop web
// behavior) so the user immediately sees a QR code and room code.
func (a *App) showRoomPopover() tea.Cmd {
	if a.roomPopover == nil {
		a.roomPopover = NewPublicRoom(a.theme)
		a.roomPopover.RoomURL = a.RoomURLFunc
	}
	var cmd tea.Cmd
	if a.statusLine.PublicRoomCode() != "" {
		cmd = a.roomPopover.SetRoomCode(a.statusLine.PublicRoomCode())
	} else {
		// Auto-create a room so the dialog opens with a QR code.
		cmd = a.roomPopover.SetJoinMode()
		if a.OnCreateRoom != nil {
			a.OnCreateRoom()
		}
	}
	a.overlay.OpenDialog(a.roomPopover)
	return cmd
}

// hideRoomPopover closes the public room popover from the overlay stack.
func (a *App) hideRoomPopover() {
	a.overlay.CloseDialog(PublicRoomDialogID)
}

// popoverVisible returns true when the room popover is open.
// This is a method for backward compatibility with HelpFooter.
func (a *App) popoverVisible() bool {
	return a.overlay.ContainsDialog(PublicRoomDialogID)
}

// handleOverlayAction interprets an Action returned by the overlay's front
// dialog and performs the corresponding side effect.
func (a *App) handleOverlayAction(action Action) (*App, tea.Cmd) {
	switch msg := action.(type) {
	case ActionClose:
		a.overlay.CloseFrontDialog()
	case ActionCreateRoom:
		if a.OnCreateRoom != nil {
			a.OnCreateRoom()
		}
	case ActionLeaveRoom:
		a.overlay.CloseFrontDialog()
		a.statusLine.SetRoomID("")
		if a.OnLeaveRoom != nil {
			a.OnLeaveRoom()
		}
	case ActionJoinRoom:
		a.statusLine.SetRoomID(msg.RoomCode)
		if a.OnJoinRoom != nil {
			a.OnJoinRoom(msg.RoomCode)
		}
	}
	return a, nil
}

// --- Public API ---

// handlePublicRoomMsg routes public room events from the client.
func (a *App) handlePublicRoomMsg(msg PublicRoomMsg) (*App, tea.Cmd) {
	var cmds []tea.Cmd
	if msg.RoomCreated != nil {
		a.statusLine.SetRoomID(msg.RoomCreated.RoomCode)
		if a.roomPopover != nil {
			cmds = append(cmds, a.roomPopover.SetRoomCode(msg.RoomCreated.RoomCode))
		}
		a.addMessage(RoleInfo, "Public room created: %s", msg.RoomCreated.RoomCode)
	}
	if msg.RoomJoined != nil {
		a.statusLine.SetRoomID(msg.RoomJoined.RoomCode)
		if a.roomPopover != nil {
			cmds = append(cmds, a.roomPopover.SetRoomCode(msg.RoomJoined.RoomCode))
		}
		a.addMessage(RoleInfo, "Joined room: %s", msg.RoomJoined.RoomCode)
	}
	if msg.RoomLeft != nil {
		a.statusLine.SetRoomID("")
		a.addMessage(RoleSystem, "Left the room")
	}
	if msg.RoomIDInvalid != nil {
		a.addMessage(RoleError, "Invalid room code: %s", msg.RoomIDInvalid.RoomCode)
	}
	return a, tea.Batch(cmds...)
}

// AddPeer adds a discovered peer to the list.
func (a *App) AddPeer(peer Peer) {
	a.peerList.AddPeer(peer)
}

// resolvePeerName looks up a peer's display name by ID. Falls back to "A peer".
func (a *App) resolvePeerName(peerID string) string {
	return a.peerList.ResolveName(peerID)
}

// RemovePeerFromRoom removes a peer's room membership. The peer is only
// fully removed when it has no remaining rooms.
func (a *App) RemovePeerFromRoom(id, roomType string) {
	a.peerList.RemovePeerFromRoom(id, roomType)
}

// SetConnectionStatus updates the connection status.
func (a *App) SetConnectionStatus(status ConnectionStatus) {
	a.connectionStatus = status
	a.statusLine.SetConnectionState(status)
}

// SetHasPairedDevices updates whether the user has paired devices.
func (a *App) SetHasPairedDevices(has bool) {
	a.statusLine.SetHasPairedDevices(has)
}

// SetPublicRoomMode sets the public room mode via the overlay stack.
// Called before the bubbletea runtime starts, so the Focus cmd is not needed.
func (a *App) SetPublicRoomMode(mode PublicRoomMode, code string) {
	a.publicRoomMode = mode
	a.publicRoomCode = code
	a.statusLine.SetRoomID(code)
	_ = a.showRoomPopover()
}

// Send sends a bubbletea message to the App.
// If the 64-slot channel buffer is full the message is dropped and a warning is logged.
func (a *App) Send(msg tea.Msg) {
	select {
	case a.msgCh <- msg:
	default:
		n := a.droppedMsgs.Add(1)
		a.logger.Warn("message dropped: channel buffer full",
			"msg_type", fmt.Sprintf("%T", msg),
			"total_dropped", n,
		)
	}
}

// SetLogger replaces the default logger. Call before starting the program.
func (a *App) SetLogger(l *slog.Logger) {
	a.logger = l
}

// DroppedMessages returns the total number of messages dropped by Send.
func (a *App) DroppedMessages() int64 {
	return a.droppedMsgs.Load()
}

// AddMessage adds a message to the log (exported, goroutine-safe).
// It sends a message through msgCh so the Bubbletea main loop appends to the log.
func (a *App) AddMessage(role MessageRole, format string, args ...any) {
	a.Send(addMessageMsg{Role: role, Format: format, Args: args})
}

func (a *App) addMessage(role MessageRole, format string, args ...any) {
	msg := Message{
		Role: role,
		Text: fmt.Sprintf(format, args...),
		Time: time.Now().Format("15:04:05"),
	}
	a.messageLog = append(a.messageLog, msg)
	if len(a.messageLog) > maxMessageLog {
		a.messageLog = a.messageLog[len(a.messageLog)-maxMessageLog:]
	}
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

	// Compute footer and toast first so we can reserve space for them.
	footer := a.helpFooter.View(a.state, a.overlay.HasDialogs())
	toastView := a.toast.Render(a.width)

	// Reserve vertical space for footer, toast, and their newline separators.
	reservedHeight := lipgloss.Height(footer) + 1 // +1 for newline before footer
	if toastView != "" {
		reservedHeight += lipgloss.Height(toastView) + 1 // +1 for newline before toast
	}
	contentHeight := a.height - reservedHeight
	if contentHeight < 1 {
		contentHeight = 1
	}

	var content string

	switch a.state {
	case StatePeerList:
		content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
	case StatePairing:
		if a.devicePairing != nil {
			content = DrawCenter(a.devicePairing.Render(a.width, contentHeight), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StateFilePicker:
		if a.filePicker != nil {
			content = DrawCenter(a.filePicker.Render(a.width, contentHeight), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StateTransferRequest:
		if a.transferRequest != nil {
			content = DrawCenter(a.transferRequest.Render(a.width, contentHeight), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StateTransferProgress:
		if a.transferProgress != nil {
			content = DrawCenter(a.transferProgress.Render(a.width), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StateTransferComplete:
		if a.transferComplete != nil {
			content = DrawCenter(a.transferComplete.Render(a.width, contentHeight), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StateTextSend:
		if a.textSend != nil {
			content = DrawCenter(a.textSend.Render(a.width, contentHeight), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StateTextReceive:
		if a.textReceive != nil {
			content = DrawCenter(a.textReceive.Render(a.width, contentHeight), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StatePairedDevices:
		if a.pairedDevices != nil {
			content = DrawCenter(a.pairedDevices.Render(a.width, contentHeight), a.width, contentHeight)
		} else {
			content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
		}
	case StateRename:
		if a.renameDialog != nil {
			content = DrawCenter(a.renameDialog.Render(a.width, a.height), a.width, a.height)
		} else {
			content = a.viewPeerList()
		}
	default:
		content = DrawCenter(a.viewPeerList(), a.width, contentHeight)
	}

	// Assemble full content with footer at bottom.
	fullContent := content + "\n" + footer
	if toastView != "" {
		fullContent += "\n" + toastView
	}

	// Overlay stack renders on top of everything.
	if a.overlay.HasDialogs() {
		overlayContent := a.overlay.Render(a.width, a.height)
		fullContent = overlayContent + "\n" + fullContent
	}

	v := tea.NewView(fullContent)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// viewStatusLine renders the two-line identity and discovery status via the StatusLine component.
func (a *App) viewStatusLine() string {
	return a.statusLine.Render(a.width)
}

func (a *App) viewPeerList() string {
	boxWidth := a.theme.clampDialogWidth(DialogContentWidth, a.width)
	return a.viewStatusLine() + "\n" + a.peerList.Render(boxWidth)
}

// --- Helper functions ---

func truncate(s string, max int) string {
	if lipgloss.Width(s) <= max {
		return s
	}
	if max < 4 {
		runes := []rune(s)
		if len(runes) > max {
			return string(runes[:max])
		}
		return s
	}
	runes := []rune(s)
	for i := len(runes); i > 0; i-- {
		truncated := string(runes[:i])
		if lipgloss.Width(truncated+"...") <= max {
			return truncated + "..."
		}
	}
	return "..."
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
