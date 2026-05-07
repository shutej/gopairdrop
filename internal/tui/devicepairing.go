package tui

import (
	"bytes"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	qrterminal "github.com/mdp/qrterminal/v3"
)

// PairMode indicates whether we're initiating or joining.
type PairMode int

const (
	PairModeInitiate PairMode = iota
	PairModeJoin
)

// pairingDigitCount is the number of digits in a PairDrop pairing code.
const pairingDigitCount = 6

// DevicePairing is the full device pairing component.
type DevicePairing struct {
	theme      Theme
	mode       PairMode
	pairKey    string // 6-digit code from server
	roomSecret string
	qrString   string
	inputs     [pairingDigitCount]textinput.Model
	focusInput int
	focusBtn   int // 0=cancel, 1=join
	waiting    bool
	error      string
	width      int
	height     int

	// PairingURL is a function that returns the full pairing URL for a given
	// pair key, suitable for embedding in a QR code. This is injected by
	// main.go to avoid hardcoding pairdrop.net in the TUI layer.
	PairingURL func(pairKey string) string

	OnCancel   func()
	OnJoin     func(pairKey string)
	OnInitiate func()
}

// NewDevicePairing creates a new DevicePairing component.
func NewDevicePairing(theme Theme) *DevicePairing {
	dp := &DevicePairing{
		theme: theme,
	}
	dp.initInputs()
	return dp
}

func (dp *DevicePairing) initInputs() {
	for i := range dp.inputs {
		m := textinput.New()
		m.CharLimit = 1
		m.SetWidth(4)
		m.Placeholder = ""
		m.Prompt = ""

		styles := textinput.DefaultDarkStyles()
		styles.Cursor.Color = dp.theme.Text
		styles.Cursor.Shape = tea.CursorBlock
		styles.Cursor.Blink = true
		styles.Focused.Text = styles.Focused.Text.Foreground(dp.theme.Text)
		styles.Blurred.Placeholder = styles.Blurred.Placeholder.Foreground(dp.theme.Border)
		m.SetStyles(styles)

		dp.inputs[i] = m
	}
	dp.inputs[0].Focus()
}

// SetInitiated is called when the server returns a pair key.
func (dp *DevicePairing) SetInitiated(pairKey, roomSecret string) {
	dp.mode = PairModeInitiate
	dp.pairKey = pairKey
	dp.roomSecret = roomSecret
	dp.waiting = true
	dp.error = ""
	dp.generateQR()
}

// SetJoinMode prepares the component for entering a pair key.
func (dp *DevicePairing) SetJoinMode() {
	dp.mode = PairModeJoin
	dp.pairKey = ""
	dp.qrString = ""
	dp.waiting = false
	dp.error = ""
	dp.focusInput = 0
	dp.clearInputs()
}

// SetError displays an error message.
func (dp *DevicePairing) SetError(msg string) {
	dp.error = msg
	dp.waiting = false
}

func (dp *DevicePairing) clearInputs() {
	for i := range dp.inputs {
		dp.inputs[i].SetValue("")
		dp.inputs[i].Blur()
	}
	dp.inputs[0].Focus()
}

func (dp *DevicePairing) generateQR() {
	if dp.pairKey == "" {
		dp.qrString = ""
		return
	}

	var pairingURL string
	if dp.PairingURL != nil {
		pairingURL = dp.PairingURL(dp.pairKey)
	}
	if pairingURL == "" {
		dp.qrString = ""
		return
	}

	var buf bytes.Buffer
	qrterminal.GenerateWithConfig(pairingURL, qrterminal.Config{
		Writer: &buf,
		// QR modules and background are rendered with high contrast for
		// camera legibility. These are raw ANSI escape strings, not lipgloss
		// colors, so they are configured via Theme.QRBlackChar/QRWhiteChar.
		BlackChar: dp.theme.QRBlackChar,
		WhiteChar: dp.theme.QRWhiteChar,
		QuietZone: 1,
	})
	dp.qrString = buf.String()
}

func (dp *DevicePairing) getCode() string {
	var sb strings.Builder
	for i := 0; i < pairingDigitCount; i++ {
		sb.WriteString(dp.inputs[i].Value())
	}
	return sb.String()
}

// Update handles messages for DevicePairing.
func (dp *DevicePairing) Update(msg tea.Msg) (*DevicePairing, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		dp.width = msg.Width
		dp.height = msg.Height
		return dp, nil
	case tea.KeyPressMsg:
		return dp.handleKey(msg)
	}
	return dp, nil
}

func (dp *DevicePairing) handleKey(msg tea.KeyPressMsg) (*DevicePairing, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if dp.OnCancel != nil {
			dp.OnCancel()
		}
		return dp, nil
	case "tab":
		dp.focusBtn = (dp.focusBtn + 1) % 2
		return dp, nil
	case "shift+tab":
		dp.focusBtn = (dp.focusBtn + 1) % 2
		return dp, nil
	case "enter":
		switch dp.focusBtn {
		case 0: // CANCEL
			if dp.OnCancel != nil {
				dp.OnCancel()
			}
		case 1: // JOIN
			code := dp.getCode()
			if len(code) == pairingDigitCount && dp.OnJoin != nil {
				dp.OnJoin(code)
			}
		}
		return dp, nil
	}

	// Character input for the digit boxes.
	key := msg.Key()
	if key.Text != "" && dp.focusInput < pairingDigitCount {
		dp.inputs[dp.focusInput].SetValue(key.Text)
		dp.advanceInput()
		return dp, nil
	}

	if msg.String() == "backspace" && dp.focusInput > 0 {
		// Move back one digit and clear it.
		dp.focusInput--
		dp.inputs[dp.focusInput].SetValue("")
		cmd := dp.inputs[dp.focusInput].Focus()
		return dp, cmd
	}

	return dp, nil
}

// advanceInput moves focus to the next digit box, clamping at the last box.
func (dp *DevicePairing) advanceInput() {
	dp.inputs[dp.focusInput].Blur()
	dp.focusInput++
	if dp.focusInput >= pairingDigitCount {
		dp.focusInput = pairingDigitCount - 1
	}
	dp.inputs[dp.focusInput].Focus()
}

// View renders the DevicePairing component.
func (dp *DevicePairing) View() string {
	const contentWidth = 48

	var sb strings.Builder

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Pair Device") + "\n\n")

	// Show QR + code in initiate mode.
	if dp.mode == PairModeInitiate && dp.pairKey != "" {
		if dp.qrString != "" {
			sb.WriteString(dp.qrString + "\n")
		}

		// Pair key as spaced digits.
		codeLine := strings.Join(strings.Split(dp.pairKey, ""), " ")
		sb.WriteString(fmt.Sprintf("Your pairing code: %s\n\n", codeLine))
		sb.WriteString("Enter this code on the other device\n")
		sb.WriteString("or scan the QR code.\n")

		if dp.waiting {
			sb.WriteString("\nWaiting for other device...\n")
		}
	}

	// Error
	if dp.error != "" {
		sb.WriteString("\n" + dp.theme.ErrorStyle.Render(dp.error) + "\n")
	}

	// Divider + input section
	sb.WriteString("\n─── OR ───────────────────────────\n\n")

	// Input boxes
	sb.WriteString(dp.renderInputBoxes() + "\n\n")
	sb.WriteString("Enter a pairing code from another device.\n\n")

	// Buttons
	cancelBtn := Button{Label: "CANCEL", Active: dp.focusBtn == 0}
	joinEnabled := len(dp.getCode()) == pairingDigitCount
	joinBtn := Button{Label: "JOIN", Active: dp.focusBtn == 1, Disabled: !joinEnabled}
	sb.WriteString(Buttons([]Button{cancelBtn, joinBtn}, dp.theme.Buttons, contentWidth-2))

	return dp.theme.boxStyle(contentWidth).Render(sb.String())
}

func (dp *DevicePairing) renderInputBoxes() string {
	var sb strings.Builder
	for i := 0; i < pairingDigitCount; i++ {
		if i > 0 {
			if i == pairingDigitCount/2 {
				sb.WriteString("  ") // Extra space in the middle (XXX XXX)
			} else {
				sb.WriteString(" ")
			}
		}
		val := dp.inputs[i].Value()
		if val == "" {
			val = " "
		}
		box := lipgloss.NewStyle().
			Width(4).
			Align(lipgloss.Center).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(dp.theme.Border).
			Render(val)
		sb.WriteString(box)
	}
	return sb.String()
}
