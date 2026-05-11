package tui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
)

// --- Per-state key maps ---

// PeerListKeys defines key bindings for the peer list state.
type PeerListKeys struct {
	Navigate, Enter, Text, Pair, Room, Name, Quit key.Binding
}

func (k PeerListKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Navigate, k.Enter, k.Text, k.Pair, k.Room, k.Name, k.Quit}
}

func (k PeerListKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// FilePickerKeys defines key bindings for the file picker state.
type FilePickerKeys struct {
	Navigate, Enter, Space, Send, Cancel key.Binding
}

func (k FilePickerKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Navigate, k.Enter, k.Space, k.Send, k.Cancel}
}

func (k FilePickerKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// TransferRequestKeys defines key bindings for the transfer request state.
type TransferRequestKeys struct {
	Tab, Enter, Esc key.Binding
}

func (k TransferRequestKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Tab, k.Enter, k.Esc}
}

func (k TransferRequestKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// TransferProgressKeys defines key bindings for the transfer progress state.
type TransferProgressKeys struct {
	Cancel key.Binding
}

func (k TransferProgressKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Cancel}
}

func (k TransferProgressKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// TransferCompleteKeys defines key bindings for the transfer complete state.
type TransferCompleteKeys struct {
	Tab, Enter, Esc key.Binding
}

func (k TransferCompleteKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Tab, k.Enter, k.Esc}
}

func (k TransferCompleteKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// TextSendKeys defines key bindings for the text send state.
type TextSendKeys struct {
	Send, Cancel key.Binding
}

func (k TextSendKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Send, k.Cancel}
}

func (k TextSendKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// TextReceiveKeys defines key bindings for the text receive state.
type TextReceiveKeys struct {
	Copy, Close key.Binding
}

func (k TextReceiveKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Copy, k.Close}
}

func (k TextReceiveKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// RenameKeys defines key bindings for the rename state.
type RenameKeys struct {
	Submit, Cancel key.Binding
}

func (k RenameKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Submit, k.Cancel}
}

func (k RenameKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// PairingKeys defines key bindings for the device pairing state.
type PairingKeys struct {
	Tab, Enter, Cancel key.Binding
}

func (k PairingKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Tab, k.Enter, k.Cancel}
}

func (k PairingKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// PairedDevicesKeys defines key bindings for the paired devices state.
type PairedDevicesKeys struct {
	Navigate, AutoAccept, Unpair, Close key.Binding
}

func (k PairedDevicesKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Navigate, k.AutoAccept, k.Unpair, k.Close}
}

func (k PairedDevicesKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// PopoverKeys defines key bindings when a popover is visible.
type PopoverKeys struct {
	Tab, Enter, Close key.Binding
}

func (k PopoverKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Tab, k.Enter, k.Close}
}

func (k PopoverKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// DefaultKeys defines fallback key bindings.
type DefaultKeys struct {
	Back, Quit key.Binding
}

func (k DefaultKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Back, k.Quit}
}

func (k DefaultKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

// --- Key map instances ---

var (
	peerListKeys = PeerListKeys{
		Navigate: key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑↓", "Navigate")),
		Enter:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "Send file")),
		Text:     key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "Send Text")),
		Pair:     key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "Pair Device")),
		Room:     key.NewBinding(key.WithKeys("j"), key.WithHelp("j", "Join Room")),
		Name:     key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "Rename")),
		Quit:     key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "Quit")),
	}

	filePickerKeys = FilePickerKeys{
		Navigate: key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑↓", "Navigate")),
		Enter:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "Select")),
		Space:    key.NewBinding(key.WithKeys(" "), key.WithHelp("Space", "Toggle")),
		Send:     key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "Send")),
		Cancel:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Cancel")),
	}

	transferRequestKeys = TransferRequestKeys{
		Tab:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("Tab", "Switch")),
		Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "Confirm")),
		Esc:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Reject")),
	}

	transferProgressKeys = TransferProgressKeys{
		Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Cancel")),
	}

	transferCompleteKeys = TransferCompleteKeys{
		Tab:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("Tab", "Switch")),
		Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "Confirm")),
		Esc:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Close")),
	}

	textSendKeys = TextSendKeys{
		Send:   key.NewBinding(key.WithKeys("ctrl+enter"), key.WithHelp("Ctrl+Enter", "Send")),
		Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Cancel")),
	}

	textReceiveKeys = TextReceiveKeys{
		Copy:  key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "Copy")),
		Close: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Close")),
	}

	renameKeys = RenameKeys{
		Submit: key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "Rename")),
		Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Cancel")),
	}

	pairingKeys = PairingKeys{
		Tab:    key.NewBinding(key.WithKeys("tab"), key.WithHelp("Tab", "Switch")),
		Enter:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "Confirm")),
		Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Cancel")),
	}

	pairedDevicesKeys = PairedDevicesKeys{
		Navigate:   key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑↓", "Navigate")),
		AutoAccept: key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "Auto-accept")),
		Unpair:     key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "Unpair")),
		Close:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Close")),
	}

	popoverKeys = PopoverKeys{
		Tab:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("Tab", "Switch")),
		Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "Confirm")),
		Close: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Close")),
	}

	defaultKeys = DefaultKeys{
		Back: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Back")),
		Quit: key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "Quit")),
	}
)

// keyMapForState returns the help.KeyMap for the given state and popover visibility.
func keyMapForState(state State, popoverVisible bool) help.KeyMap {
	if popoverVisible {
		return popoverKeys
	}

	switch state {
	case StatePeerList:
		return peerListKeys
	case StateFilePicker:
		return filePickerKeys
	case StateTransferRequest:
		return transferRequestKeys
	case StateTransferProgress:
		return transferProgressKeys
	case StateTransferComplete:
		return transferCompleteKeys
	case StateTextSend:
		return textSendKeys
	case StateTextReceive:
		return textReceiveKeys
	case StatePairing:
		return pairingKeys
	case StatePairedDevices:
		return pairedDevicesKeys
	case StateRename:
		return renameKeys
	default:
		return defaultKeys
	}
}

// HelpFooter wraps help.Model to render context-sensitive keyboard shortcuts.
type HelpFooter struct {
	help help.Model
}

// NewHelpFooter creates a new HelpFooter.
func NewHelpFooter() *HelpFooter {
	h := help.New()
	h.ShortSeparator = " │ "
	return &HelpFooter{help: h}
}

// SetTheme updates the styles to match the given theme.
func (h *HelpFooter) SetTheme(theme Theme) {
	h.help.Styles.ShortKey = lipgloss.NewStyle().Bold(true).Foreground(theme.Text)
	h.help.Styles.ShortDesc = lipgloss.NewStyle().Foreground(theme.Dim)
	h.help.Styles.ShortSeparator = lipgloss.NewStyle().Foreground(theme.Border)
}

// SetWidth updates the available width.
func (h *HelpFooter) SetWidth(w int) {
	h.help.SetWidth(w)
}

// View renders the help footer for the given state.
func (h *HelpFooter) View(state State, popoverVisible bool) string {
	km := keyMapForState(state, popoverVisible)
	return h.help.View(km)
}
