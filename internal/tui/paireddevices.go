package tui

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// pairedDeviceItem wraps a PairedDevice for use with bubbles/v2/list.
type pairedDeviceItem struct {
	device PairedDevice
}

func (i pairedDeviceItem) FilterValue() string {
	return i.device.DisplayName + " " + i.device.DeviceName
}

// pairedDeviceDelegate renders individual paired device items.
type pairedDeviceDelegate struct {
	theme Theme
}

func (d pairedDeviceDelegate) Height() int  { return 1 }
func (d pairedDeviceDelegate) Spacing() int { return 0 }

func (d pairedDeviceDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d pairedDeviceDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	di, ok := item.(pairedDeviceItem)
	if !ok {
		return
	}

	prefix := "  "
	if index == m.Index() {
		prefix = "▸ "
	}

	name := fmt.Sprintf("%s%s (%s)", prefix, truncate(di.device.DisplayName, 20), truncate(di.device.DeviceName, 12))
	if di.device.AutoAccept {
		autoStyle := lipgloss.NewStyle().Foreground(d.theme.Success)
		name += "  " + autoStyle.Render("[Auto-accept]")
	}

	fmt.Fprint(w, name)
}

// PairedDevices manages the list of paired devices using bubbles/v2/list.
type PairedDevices struct {
	list  list.Model
	theme Theme
}

// PairedDevicesDialogID is the unique identifier for PairedDevices dialogs.
const PairedDevicesDialogID = "paired-devices"

// NewPairedDevices creates a new PairedDevices component.
func NewPairedDevices(theme Theme, devices []PairedDevice) *PairedDevices {
	items := devicesToItems(devices)
	delegate := pairedDeviceDelegate{theme: theme}

	l := list.New(items, delegate, DialogContentWidthMedium, 10)
	l.Title = "Paired Devices"
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(false)
	l.SetShowPagination(false)
	l.DisableQuitKeybindings()
	l.Styles.TitleBar = lipgloss.NewStyle()
	l.Styles.Title = lipgloss.NewStyle().Bold(true)

	return &PairedDevices{
		list:  l,
		theme: theme,
	}
}

// SetDevices updates the device list, clamping the selection if needed.
func (pd *PairedDevices) SetDevices(devices []PairedDevice) {
	pd.list.SetItems(devicesToItems(devices))
	if len(devices) == 0 {
		pd.list.ResetSelected()
	} else if pd.list.Index() >= len(devices) {
		pd.list.Select(len(devices) - 1)
	}
}

// ID implements Dialog.
func (pd *PairedDevices) ID() string {
	return PairedDevicesDialogID
}

// HandleMsg processes a message and returns an Action if one was triggered.
// Returns nil when no action is needed.
func (pd *PairedDevices) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return pd.handleKey(msg), nil
	}
	return nil, nil
}

func (pd *PairedDevices) handleKey(msg tea.KeyPressMsg) Action {
	switch msg.String() {
	case "a":
		if item, ok := pd.selectedDevice(); ok {
			newAutoAccept := !item.device.AutoAccept
			updated := item.device
			updated.AutoAccept = newAutoAccept
			pd.list.SetItem(pd.list.Index(), pairedDeviceItem{device: updated})
			return ActionToggleAutoAccept{
				RoomSecret: item.device.RoomSecret,
				Enabled:    newAutoAccept,
			}
		}
	case "d":
		if item, ok := pd.selectedDevice(); ok {
			return ActionUnpair{RoomSecret: item.device.RoomSecret}
		}
	case "p":
		return ActionInitiatePairing{}
	case "esc":
		return ActionClose{}
	default:
		// Delegate navigation keys (up/down/pgup/pgdn/home/end) to the list.
		pd.list, _ = pd.list.Update(msg)
	}
	return nil
}

// Render renders the PairedDevices list.
func (pd *PairedDevices) Render(width, height int) string {
	boxWidth := pd.theme.clampDialogWidth(DialogContentWidthMedium, width)
	contentWidth := pd.theme.boxContentWidth(boxWidth)
	if len(pd.list.Items()) == 0 {
		return pd.renderEmpty(boxWidth)
	}

	// Title (1 line) + gap (1 line) from list component chrome.
	listHeight := len(pd.list.Items()) + 2
	pd.list.SetSize(contentWidth, listHeight)

	return pd.theme.boxStyle(boxWidth).Render(pd.list.View())
}

func (pd *PairedDevices) renderEmpty(boxWidth int) string {
	title := lipgloss.NewStyle().Bold(true).Render("Paired Devices")
	body := title + "\n\nNo paired devices.\nPress 'p' to pair a new device."
	return pd.theme.boxStyle(boxWidth).Render(body)
}

// selectedDevice returns the currently selected device item, if any.
func (pd *PairedDevices) selectedDevice() (pairedDeviceItem, bool) {
	item := pd.list.SelectedItem()
	if item == nil {
		return pairedDeviceItem{}, false
	}
	di, ok := item.(pairedDeviceItem)
	return di, ok
}

// Devices returns the current list of paired devices.
func (pd *PairedDevices) Devices() []PairedDevice {
	items := pd.list.Items()
	devices := make([]PairedDevice, len(items))
	for i, item := range items {
		if di, ok := item.(pairedDeviceItem); ok {
			devices[i] = di.device
		}
	}
	return devices
}

func devicesToItems(devices []PairedDevice) []list.Item {
	items := make([]list.Item, len(devices))
	for i, d := range devices {
		items[i] = pairedDeviceItem{device: d}
	}
	return items
}
