package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// PairedDevices manages the list of paired devices.
type PairedDevices struct {
	theme    Theme
	devices  []PairedDevice
	selected int
	focusBtn int // 0=close, 1=unpair, 2=pair new
	width    int
	height   int

	OnClose            func()
	OnUnpair           func(roomSecret string)
	OnToggleAutoAccept func(roomSecret string, enabled bool)
	OnPairNew          func()
}

// NewPairedDevices creates a new PairedDevices component.
func NewPairedDevices(theme Theme, devices []PairedDevice) *PairedDevices {
	return &PairedDevices{
		theme:   theme,
		devices: devices,
	}
}

// Update handles messages for PairedDevices.
func (pd *PairedDevices) Update(msg tea.Msg) (*PairedDevices, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		pd.width = msg.Width
		pd.height = msg.Height
		return pd, nil
	case tea.KeyPressMsg:
		return pd.handleKey(msg)
	}
	return pd, nil
}

func (pd *PairedDevices) handleKey(msg tea.KeyPressMsg) (*PairedDevices, tea.Cmd) {
	switch msg.String() {
	case "up":
		if pd.selected > 0 {
			pd.selected--
		}
	case "down":
		if pd.selected < len(pd.devices)-1 {
			pd.selected++
		}
	case "a":
		if pd.selected < len(pd.devices) {
			d := pd.devices[pd.selected]
			pd.devices[pd.selected].AutoAccept = !d.AutoAccept
			if pd.OnToggleAutoAccept != nil {
				pd.OnToggleAutoAccept(d.RoomSecret, pd.devices[pd.selected].AutoAccept)
			}
		}
	case "d":
		if pd.selected < len(pd.devices) && pd.OnUnpair != nil {
			pd.OnUnpair(pd.devices[pd.selected].RoomSecret)
		}
	case "tab":
		pd.focusBtn = (pd.focusBtn + 1) % 3
	case "shift+tab":
		pd.focusBtn = (pd.focusBtn + 2) % 3
	case "enter":
		switch pd.focusBtn {
		case 0:
			if pd.OnClose != nil {
				pd.OnClose()
			}
		case 1:
			if pd.selected < len(pd.devices) && pd.OnUnpair != nil {
				pd.OnUnpair(pd.devices[pd.selected].RoomSecret)
			}
		case 2:
			if pd.OnPairNew != nil {
				pd.OnPairNew()
			}
		}
	case "esc":
		if pd.OnClose != nil {
			pd.OnClose()
		}
	}
	return pd, nil
}

// SetDevices updates the device list.
func (pd *PairedDevices) SetDevices(devices []PairedDevice) {
	pd.devices = devices
	if pd.selected >= len(devices) {
		pd.selected = max(0, len(devices)-1)
	}
}

// View renders the PairedDevices list.
func (pd *PairedDevices) View() string {
	const contentWidth = 48

	autoStyle := lipgloss.NewStyle().Foreground(pd.theme.Success)

	var sb fmt.Stringer = &contentBuilder{}
	b := sb.(*contentBuilder)

	b.line(lipgloss.NewStyle().Bold(true).Render("Paired Devices"))
	b.line("")

	if len(pd.devices) == 0 {
		b.line("No paired devices.")
		b.line("Press 'p' or PAIR to pair a new device.")
	} else {
		for i, d := range pd.devices {
			prefix := "  "
			if i == pd.selected {
				prefix = "▸ "
			}
			name := fmt.Sprintf("%s%s (%s)", prefix, truncate(d.DisplayName, 20), truncate(d.DeviceName, 12))
			if d.AutoAccept {
				name += "  " + autoStyle.Render("[Auto-accept]")
			}
			b.line(name)
		}
	}

	b.line("")

	// Buttons
	closeBtn := Button{Label: "CLOSE", Active: pd.focusBtn == 0}
	unpairBtn := Button{Label: "UNPAIR", Active: pd.focusBtn == 1, Disabled: len(pd.devices) == 0}
	pairBtn := Button{Label: "PAIR", Active: pd.focusBtn == 2}
	b.line(Buttons([]Button{closeBtn, unpairBtn, pairBtn}, pd.theme.Buttons, contentWidth-2))

	return pd.theme.boxStyle(contentWidth).Render(b.String())
}

// contentBuilder is a simple string accumulator for dialog content.
type contentBuilder struct {
	lines []string
}

func (cb *contentBuilder) line(s string) {
	cb.lines = append(cb.lines, s)
}

func (cb *contentBuilder) String() string {
	result := ""
	for i, l := range cb.lines {
		if i > 0 {
			result += "\n"
		}
		result += l
	}
	return result
}
