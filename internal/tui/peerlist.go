package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// PeerList is an imperative component that displays discovered peers
// and manages selection state. It is NOT a tea.Model — the main App
// calls its methods directly from Update().
type PeerList struct {
	peers    []Peer
	selected int
	theme    Theme
}

// NewPeerList creates a new PeerList with the given theme.
func NewPeerList(theme Theme) *PeerList {
	return &PeerList{
		theme: theme,
	}
}

// SetPeers replaces the entire peer list and resets selection to 0.
func (p *PeerList) SetPeers(peers []Peer) {
	p.peers = peers
	p.selected = 0
}

// AddPeer adds a peer to the list. If a peer with the same ID already
// exists, it is updated in place instead of appending a duplicate.
func (p *PeerList) AddPeer(peer Peer) {
	for i, existing := range p.peers {
		if existing.ID == peer.ID {
			p.peers[i] = peer
			return
		}
	}
	p.peers = append(p.peers, peer)
}

// RemovePeer removes a peer by ID. Adjusts selection if it would
// be out of bounds after removal.
func (p *PeerList) RemovePeer(id string) {
	for i, peer := range p.peers {
		if peer.ID == id {
			p.peers = append(p.peers[:i], p.peers[i+1:]...)
			if p.selected >= len(p.peers) {
				p.selected = len(p.peers) - 1
			}
			if p.selected < 0 {
				p.selected = 0
			}
			break
		}
	}
}

// SelectNext moves selection down, wrapping around.
func (p *PeerList) SelectNext() {
	if len(p.peers) == 0 {
		return
	}
	p.selected = (p.selected + 1) % len(p.peers)
}

// SelectPrev moves selection up, wrapping around.
func (p *PeerList) SelectPrev() {
	if len(p.peers) == 0 {
		return
	}
	p.selected = (p.selected - 1 + len(p.peers)) % len(p.peers)
}

// SelectIndex sets the selection to a specific index.
// Returns false if the index is out of bounds.
func (p *PeerList) SelectIndex(i int) bool {
	if i < 0 || i >= len(p.peers) {
		return false
	}
	p.selected = i
	return true
}

// SelectedPeer returns a pointer to the currently selected peer,
// or nil if the list is empty.
func (p *PeerList) SelectedPeer() *Peer {
	if len(p.peers) == 0 || p.selected < 0 || p.selected >= len(p.peers) {
		return nil
	}
	return &p.peers[p.selected]
}

// SelectedIndex returns the current selection index.
func (p *PeerList) SelectedIndex() int {
	return p.selected
}

// Peers returns the current peer slice.
func (p *PeerList) Peers() []Peer {
	return p.peers
}

// Len returns the number of peers.
func (p *PeerList) Len() int {
	return len(p.peers)
}

// UpdatePeerDisplayName updates the display name of a peer by ID.
// Returns true if the peer was found and updated.
func (p *PeerList) UpdatePeerDisplayName(peerID, displayName string) bool {
	for i, peer := range p.peers {
		if peer.ID == peerID {
			p.peers[i].DisplayName = displayName
			return true
		}
	}
	return false
}

// ResolveName looks up a peer's display name by ID. Falls back to "A peer".
func (p *PeerList) ResolveName(peerID string) string {
	for _, peer := range p.peers {
		if peer.ID == peerID {
			return peer.DisplayName
		}
	}
	return "A peer"
}

// HandleMouseClick handles a mouse click at the given row relative to the
// start of the peer entries (row 0 = first peer). Returns true if a peer
// was selected.
func (p *PeerList) HandleMouseClick(peerRow int) bool {
	if peerRow >= 0 && peerRow < len(p.peers) {
		p.selected = peerRow
		return true
	}
	return false
}

// Render renders the peer list box including title. The returned string
// includes the "Discovered Peers" heading inside a bordered box.
func (p *PeerList) Render(contentWidth int) string {
	var content strings.Builder

	content.WriteString(lipgloss.NewStyle().Bold(true).Render("Discovered Peers") + "\n\n")

	if len(p.peers) == 0 {
		content.WriteString("No peers discovered.\n")
		content.WriteString("Waiting for peers on the local network...\n")
	} else {
		for i, peer := range p.peers {
			content.WriteString(p.renderPeerLine(peer, i == p.selected))
			content.WriteString("\n")
		}
	}

	return p.theme.boxStyle(contentWidth).Render(content.String())
}

// deviceType classifies a device based on its name.
type deviceType int

const (
	deviceDesktop deviceType = iota
	devicePhone
	deviceTablet
)

// deviceIcon returns a Unicode icon for the device type.
func deviceIcon(dt deviceType) string {
	switch dt {
	case devicePhone:
		return "📱"
	case deviceTablet:
		return "📱"
	default:
		return "💻"
	}
}

// detectDeviceType guesses the device category from a PairDrop device name.
// PairDrop device names are strings like "iPhone", "iPad", "Linux", "Mac", etc.
func detectDeviceType(deviceName string) deviceType {
	lower := strings.ToLower(deviceName)
	switch {
	case strings.Contains(lower, "ipad") ||
		strings.Contains(lower, "tablet"):
		return deviceTablet
	case strings.Contains(lower, "iphone") ||
		strings.Contains(lower, "android") ||
		strings.Contains(lower, "phone") ||
		strings.Contains(lower, "mobile"):
		return devicePhone
	default:
		return deviceDesktop
	}
}

// renderPeerLine renders a single peer entry with selection marker,
// device icon, colored room badge, and RTC indicator.
func (p *PeerList) renderPeerLine(peer Peer, selected bool) string {
	name := peer.DisplayName
	if name == "" {
		name = "Unknown"
	}

	var b strings.Builder

	// Selection prefix.
	if selected {
		b.WriteString(lipgloss.NewStyle().Foreground(p.theme.Primary).Render("▸ "))
	} else {
		b.WriteString("  ")
	}

	// Device icon.
	dt := detectDeviceType(peer.DeviceName)
	b.WriteString(deviceIcon(dt))
	b.WriteString(" ")

	// Display name (bold when selected).
	if selected {
		b.WriteString(lipgloss.NewStyle().Bold(true).Render(name))
	} else {
		b.WriteString(name)
	}

	// Device name (dimmed).
	if peer.DeviceName != "" {
		b.WriteString(" ")
		b.WriteString(lipgloss.NewStyle().Foreground(p.theme.Dim).Render(peer.DeviceName))
	}

	// Room type badge with colored background.
	badge := p.roomBadge(peer.RoomType)
	if badge != "" {
		b.WriteString(" ")
		b.WriteString(badge)
	}

	// RTC indicator.
	if peer.RTCSupported {
		b.WriteString(" ")
		b.WriteString(lipgloss.NewStyle().Foreground(p.theme.Success).Render("⚡"))
	}

	return b.String()
}

// roomBadge returns a styled room-type label.
func (p *PeerList) roomBadge(roomType string) string {
	switch roomType {
	case "ip":
		return lipgloss.NewStyle().
			Foreground(p.theme.Dim).
			Render("IP")
	case "secret":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")).
			Background(p.theme.Primary).
			Padding(0, 1).
			Render("🔒 Secret")
	case "public":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")).
			Background(p.theme.Warning).
			Padding(0, 1).
			Render("🌐 Public")
	default:
		return ""
	}
}
