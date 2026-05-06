package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
)

// App is the main Bubbletea V2 model.
type App struct {
	peers          []Peer
	selectedPeer   int
	state          State
	messageLog     []Message
	transfer       *TransferState
	pairing        *PairingState
	publicRoomMode PublicRoomMode
	publicRoomCode string
	connectionStatus ConnectionStatus
	viewport       viewport.Model
	width          int
	height         int
	ready          bool
	input          string
	showInput      bool
	publicRoom     *PublicRoom
	selfDisplayName  string
	selfDeviceName   string
	statusLine       StatusLineState
	popoverVisible   bool
	roomPopover      *PublicRoom
	msgCh            chan tea.Msg
}

// NewApp creates a new App.
func NewApp() *App {
	vp := viewport.New()
	vp.SoftWrap = true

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
		msgCh: make(chan tea.Msg, 64),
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
		if a.publicRoom != nil {
			a.publicRoom.width = msg.Width
			a.publicRoom.height = msg.Height
		}
		return a, nil

	case tea.KeyPressMsg:
		// Handle esc for popover before delegation
		if a.popoverVisible && msg.String() == "esc" {
			a.hideRoomPopover()
			return a, nil
		}
		// Delegate to popover if visible
		if a.popoverVisible && a.roomPopover != nil {
			var cmd tea.Cmd
			a.roomPopover, cmd = a.roomPopover.Update(msg)
			return a, cmd
		}
		// Delegate to publicRoom if in public room state
		if a.state == StatePublicRoom && a.publicRoom != nil {
			var cmd tea.Cmd
			a.publicRoom, cmd = a.publicRoom.Update(msg)
			return a, cmd
		}
		return a.handleKey(msg)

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
		return a, a.msgReader()

	case PeerLeftMsg:
		a.RemovePeer(msg.PeerID)
		return a, a.msgReader()

	case PeersMsg:
		a.peers = msg.Peers
		a.selectedPeer = 0
		return a, a.msgReader()
	}

	return a, nil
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
	// Display name edit mode takes priority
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
			a.addMessage(RoleInfo, "Selected peer: %s (%s)", peer.DisplayName, peer.DeviceName)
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
		a.publicRoom = NewPublicRoom()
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

// showRoomPopover opens the public room popover overlay.
func (a *App) showRoomPopover() {
	if a.roomPopover == nil {
		a.roomPopover = NewPublicRoom()
	}
	a.roomPopover.OnClose = func() {
		a.popoverVisible = false
	}
	a.roomPopover.OnLeave = func() {
		a.popoverVisible = false
		a.statusLine.PublicRoomCode = ""
		a.statusLine.Discovery = DiscoveryIP
	}
	a.roomPopover.OnJoin = func(roomCode string) {
		a.statusLine.PublicRoomCode = roomCode
		a.statusLine.Discovery = DiscoveryPublicRoom
	}
	a.roomPopover.SetJoinMode()
	a.popoverVisible = true
}

// hideRoomPopover closes the public room popover overlay.
func (a *App) hideRoomPopover() {
	a.popoverVisible = false
}

// AddMessage adds a message to the log.

// Send sends a bubbletea message to the App.
func (a *App) Send(msg tea.Msg) {
	select {
	case a.msgCh <- msg:
	default:
	}
}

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
	var style lipgloss.Style
	switch msg.Role {
	case RoleError:
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	case RolePeerJoined:
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	case RolePeerLeft:
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	case RoleTransfer:
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))
	case RoleSystem:
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
	default:
		style = lipgloss.NewStyle()
	}

	return fmt.Sprintf("[%s] %s", msg.Time, style.Render(msg.Text))
}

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
		content = a.viewPairing()
	case StatePublicRoom:
		if a.publicRoom != nil {
			content = a.publicRoom.View()
		} else {
			content = a.viewPublicRoom()
		}
	case StateTransferProgress:
		content = a.viewTransferProgress()
	default:
		content = a.viewPeerList()
	}

	footer := a.viewFooter()
	fullContent := content + "\n" + footer

	if a.popoverVisible && a.roomPopover != nil {
		popover := a.viewRoomPopover()
		fullContent = popover + "\n" + fullContent
	}

	v := tea.NewView(fullContent)
	v.AltScreen = true
	return v
}

// viewStatusLine renders the single-line status bar.
func (a *App) viewStatusLine() string {
	displayName := a.statusLine.DisplayName
	if displayName == "" {
		displayName = "Unknown"
	}

	// Truncate display name if needed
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

	// Set fixed dimensions for the popover
	const popoverWidth = 50
	const popoverHeight = 20

	a.roomPopover.width = popoverWidth
	a.roomPopover.height = popoverHeight

	popoverContent := a.roomPopover.View()

	// Build a bordered box
	var sb strings.Builder
	lines := strings.Split(popoverContent, "\n")

	// Add top border
	sb.WriteString("┌")
	for i := 0; i < popoverWidth; i++ {
		sb.WriteString("─")
	}
	sb.WriteString("┐\n")

	// Add content lines with borders
	for _, line := range lines {
		sb.WriteString("│")
		if len(line) < popoverWidth {
			sb.WriteString(line)
			sb.WriteString(strings.Repeat(" ", popoverWidth-len(line)))
		} else {
			sb.WriteString(line[:popoverWidth])
		}
		sb.WriteString("│\n")
	}

	// Add bottom border
	sb.WriteString("└")
	for i := 0; i < popoverWidth; i++ {
		sb.WriteString("─")
	}
	sb.WriteString("┘")

	return sb.String()
}

func (a *App) viewPeerList() string {
	var sb strings.Builder

	sb.WriteString(a.viewStatusLine())
	sb.WriteString("\n")
	sb.WriteString("┌ Discovered Peers ─────────────────────────┐\n")

	if len(a.peers) == 0 {
		sb.WriteString("│ No peers discovered.                         │\n")
		sb.WriteString("│ Waiting for peers on the local network...    │\n")
	} else {
		for i, peer := range a.peers {
			line := fmt.Sprintf("│ %s", renderPeerLine(peer, i == a.selectedPeer))
			sb.WriteString(padLine(line, 42))
			sb.WriteString("\n")
		}
	}

	sb.WriteString("└────────────────────────────────────────────┘\n")
	sb.WriteString("\n  ↑↓ Navigate  Enter Select  Q Quit")

	return sb.String()
}

func (a *App) viewPairing() string {
	var sb strings.Builder

	sb.WriteString(a.viewStatusLine())
	sb.WriteString("\n")
	sb.WriteString("┌ Pairing ───────────────────────────────────┐\n")

	if a.pairing != nil {
		fmt.Fprintf(&sb, "│ Pair Code: %s                              │\n", a.pairing.PairKey)
		sb.WriteString("│                                              │\n")
		sb.WriteString("│  QR Code would be rendered here              │\n")
		sb.WriteString("│  (ANSI color blocks for phone scanning)      │\n")
		sb.WriteString("│                                              │\n")
		sb.WriteString("│  Share this code with the other device       │\n")
	}

	sb.WriteString("└────────────────────────────────────────────┘\n")
	sb.WriteString("\n  Esc Cancel")

	return sb.String()
}

func (a *App) viewPublicRoom() string {
	var sb strings.Builder

	sb.WriteString(a.viewStatusLine())
	sb.WriteString("\n")
	sb.WriteString("┌ Public Room ───────────────────────────────┐\n")

	if a.publicRoomMode == ModeCreate {
		sb.WriteString("│ Creating public room...                      │\n")
	} else {
		if a.publicRoomCode != "" {
			fmt.Fprintf(&sb, "│ Joining room: %s                           │\n", a.publicRoomCode)
		} else {
			sb.WriteString("│ Enter room code:                             │\n")
			if a.showInput {
				fmt.Fprintf(&sb, "│ > %s_                                        │\n", a.input)
			} else {
				sb.WriteString("│                                              │\n")
			}
		}
	}

	sb.WriteString("└────────────────────────────────────────────┘\n")
	sb.WriteString("\n  Enter Confirm  Esc Cancel")

	return sb.String()
}

func (a *App) viewTransferProgress() string {
	var sb strings.Builder

	sb.WriteString(a.viewStatusLine())
	sb.WriteString("\n")
	sb.WriteString("┌ File Transfer ─────────────────────────────┐\n")

	if a.transfer != nil {
		fmt.Fprintf(&sb, "│ Peer: %s%s                              │\n",
			a.transfer.PeerName, dirSymbol(a.transfer.Direction))
		fmt.Fprintf(&sb, "│ File: %s%s                          │\n",
			truncate(a.transfer.FileName, 28), sizeSuffix(a.transfer.TotalSize))

		progress := float64(0)
		if a.transfer.TotalSize > 0 {
			sent := a.transfer.BytesSent
			if a.transfer.Direction == DirRecv {
				sent = a.transfer.BytesRecv
			}
			progress = float64(sent) / float64(a.transfer.TotalSize)
		}

		bar := renderProgressBar(progress)
		fmt.Fprintf(&sb, "│ %s %d%%                                 │\n",
			bar, int(progress*100))

		switch a.transfer.Status {
		case StatusComplete:
			sb.WriteString("│ ✓ Transfer complete!                       │\n")
		case StatusFailed:
			sb.WriteString("│ ✗ Transfer failed                          │\n")
		}
	}

	sb.WriteString("└────────────────────────────────────────────┘\n")

	return sb.String()
}

func (a *App) viewFooter() string {
	return "gopairdrop — Terminal UI for PairDrop"
}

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

	return fmt.Sprintf("%s%s (%s)%s", prefix, name, device, rtc)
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
