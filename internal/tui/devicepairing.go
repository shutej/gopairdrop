package tui

import (
	"bytes"
	"strings"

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

// DevicePairingDialogID is the unique identifier for DevicePairing dialogs.
const DevicePairingDialogID = "device-pairing"

const (
	dpActionCancel = "cancel"
	dpActionPair   = "pair"
)

// DevicePairing is the full device pairing component.
// In Initiate mode it shows QR code + 6-digit code + OR divider + code input.
// In Join mode it shows just the code input + buttons.
type DevicePairing struct {
	theme      Theme
	mode       PairMode
	pairKey    string // 6-digit code from server
	roomSecret string
	qrString   string
	waiting    bool
	error      string
	width      int
	height     int

	// Code input (used in both modes for entering another device's code).
	codeValue string
	buttonIdx int // 0=Cancel, 1=Pair

	// PairingURL is a function that returns the full pairing URL for a given
	// pair key, suitable for embedding in a QR code. This is injected by
	// main.go to avoid hardcoding pairdrop.net in the TUI layer.
	PairingURL func(pairKey string) string
}

// NewDevicePairing creates a new DevicePairing component.
func NewDevicePairing(theme Theme) *DevicePairing {
	dp := &DevicePairing{
		theme: theme,
	}
	dp.resetInput()
	return dp
}

func (dp *DevicePairing) resetInput() {
	dp.codeValue = ""
	dp.buttonIdx = 0
}

// SetInitiated is called when the server returns a pair key.
func (dp *DevicePairing) SetInitiated(pairKey, roomSecret string) {
	dp.mode = PairModeInitiate
	dp.pairKey = pairKey
	dp.roomSecret = roomSecret
	dp.waiting = true
	dp.error = ""
	dp.resetInput()
	dp.generateQR()
}

// SetJoinMode prepares the component for entering a pair key.
func (dp *DevicePairing) SetJoinMode() {
	dp.mode = PairModeJoin
	dp.pairKey = ""
	dp.qrString = ""
	dp.waiting = false
	dp.error = ""
	dp.resetInput()
}

// SetError displays an error message.
func (dp *DevicePairing) SetError(msg string) {
	dp.error = msg
	dp.waiting = false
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
		Writer:     &buf,
		Level:      qrterminal.L,
		HalfBlocks: true,
		QuietZone:  1,
	})
	dp.qrString = buf.String()
}

// Init initializes the DevicePairing component.
func (dp *DevicePairing) Init() tea.Cmd {
	return nil
}

// ID implements Dialog.
func (dp *DevicePairing) ID() string {
	return DevicePairingDialogID
}

// buttons returns the ordered button labels.
func (dp *DevicePairing) buttons() []string {
	return []string{"Cancel", "Pair"}
}

// buttonActions returns the action strings matching buttons().
func (dp *DevicePairing) buttonActions() []string {
	return []string{dpActionCancel, dpActionPair}
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (dp *DevicePairing) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		dp.width = msg.Width
		dp.height = msg.Height
		return nil, nil
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return ActionClose{}, nil
		}

		// Route typed digits to the code input.
		key := msg.Key()
		if key.Text != "" {
			// Only accept digits.
			for _, c := range key.Text {
				if c < '0' || c > '9' {
					return nil, nil
				}
			}
			if len(dp.codeValue) < pairingDigitCount {
				dp.codeValue += key.Text
				if len(dp.codeValue) > pairingDigitCount {
					dp.codeValue = dp.codeValue[:pairingDigitCount]
				}
			}
			return nil, nil
		}
		if msg.String() == "backspace" {
			if len(dp.codeValue) > 0 {
				dp.codeValue = dp.codeValue[:len(dp.codeValue)-1]
			}
			return nil, nil
		}

		numButtons := len(dp.buttons())
		switch msg.String() {
		case "tab", "right", "l":
			dp.buttonIdx = (dp.buttonIdx + 1) % numButtons
			return nil, nil
		case "shift+tab", "left", "h":
			dp.buttonIdx = (dp.buttonIdx - 1 + numButtons) % numButtons
			return nil, nil
		case "enter":
			return dp.resolveAction(), nil
		}
	}

	return nil, nil
}

// resolveAction maps the selected button to an Action type.
func (dp *DevicePairing) resolveAction() Action {
	action := dp.buttonActions()[dp.buttonIdx]
	switch action {
	case dpActionPair:
		if len(dp.codeValue) == pairingDigitCount {
			return ActionJoinPairing{Key: dp.codeValue}
		}
		// Not enough digits, stay open.
		return nil
	default:
		return ActionClose{}
	}
}

// Update forwards non-key messages to internal models for state management.
func (dp *DevicePairing) Update(msg tea.Msg) (*DevicePairing, tea.Cmd) {
	return dp, nil
}

// Render implements Dialog.
func (dp *DevicePairing) Render(width, height int) string {
	dp.width = width
	dp.height = height
	return dp.view()
}

// view renders the DevicePairing component content.
func (dp *DevicePairing) view() string {
	var sb strings.Builder

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Pair Device") + "\n\n")

	boxWidth := dp.theme.clampDialogWidth(DialogContentWidthWide, dp.width)
	contentWidth := dp.theme.boxContentWidth(boxWidth)
	if dp.mode == PairModeInitiate {
		sb.WriteString(dp.viewInitiate(contentWidth))
	} else {
		sb.WriteString(dp.viewJoin(contentWidth))
	}

	return dp.theme.boxStyle(boxWidth).Render(sb.String())
}

// center renders text centered within the given width.
func (dp *DevicePairing) center(text string, width int) string {
	return lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Center).
		Render(text)
}

func (dp *DevicePairing) viewInitiate(contentWidth int) string {
	var sb strings.Builder

	// Show QR + code.
	if dp.pairKey != "" {
		if dp.qrString != "" {
			qrLines := strings.Split(strings.TrimRight(dp.qrString, "\n"), "\n")
			for _, line := range qrLines {
				sb.WriteString(dp.center(line, contentWidth))
				sb.WriteString("\n")
			}
			sb.WriteString("\n")
		}

		// Pair key as spaced digits.
		codeLine := formatPairCode(dp.pairKey)
		sb.WriteString(dp.center(codeLine, contentWidth))
		sb.WriteString("\n\n")

		sb.WriteString(dp.center("Input this key on another device\nor scan the QR code.", contentWidth))
		sb.WriteString("\n\n")
	}

	// "OR" horizontal divider.
	sb.WriteString(dp.renderDivider(contentWidth))
	sb.WriteString("\n\n")

	// 6-digit input boxes.
	sb.WriteString(dp.center(dp.renderInputBoxes(), contentWidth))
	sb.WriteString("\n\n")

	sb.WriteString(dp.center("Enter key from another device here.", contentWidth))
	sb.WriteString("\n")

	if dp.waiting && dp.codeValue == "" {
		sb.WriteString("\n")
		sb.WriteString(dp.center("Waiting for other device...", contentWidth))
		sb.WriteString("\n")
	}

	// Error.
	if dp.error != "" {
		sb.WriteString("\n")
		sb.WriteString(dp.center(dp.theme.ErrorStyle.Render(dp.error), contentWidth))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(dp.center(dp.renderButtons(), contentWidth))

	return sb.String()
}

func (dp *DevicePairing) viewJoin(contentWidth int) string {
	var sb strings.Builder

	// Error.
	if dp.error != "" {
		sb.WriteString(dp.center(dp.theme.ErrorStyle.Render(dp.error), contentWidth))
		sb.WriteString("\n\n")
	}

	// 6-digit input boxes.
	sb.WriteString(dp.center(dp.renderInputBoxes(), contentWidth))
	sb.WriteString("\n\n")

	sb.WriteString(dp.center("Enter the 6-digit code shown\non the other device.", contentWidth))
	sb.WriteString("\n\n")

	// Action buttons.
	sb.WriteString(dp.center(dp.renderButtons(), contentWidth))

	return sb.String()
}

// renderDivider renders a horizontal line with centered "OR" text.
func (dp *DevicePairing) renderDivider(width int) string {
	label := "\u00a0OR\u00a0"
	lineLen := width - lipgloss.Width(label)
	if lineLen < 2 {
		return dp.center(label, width)
	}
	left := lineLen / 2
	right := lineLen - left

	dimStyle := lipgloss.NewStyle().Foreground(dp.theme.Dim).Inline(true)
	return dimStyle.Render(strings.Repeat("─", left) + label + strings.Repeat("─", right))
}

// renderInputBoxes renders the 6-digit input boxes in a horizontal row,
// split into two groups of 3 with a gap between them.
func (dp *DevicePairing) renderInputBoxes() string {
	val := dp.codeValue
	var boxes []string
	for i := 0; i < pairingDigitCount; i++ {
		ch := " "
		if i < len(val) {
			ch = string(val[i])
		}
		box := lipgloss.NewStyle().
			Width(4).
			Align(lipgloss.Center).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(dp.theme.Border).
			Render(ch)
		boxes = append(boxes, box)
		// Add a gap between the two groups of 3.
		if i == 2 {
			boxes = append(boxes, "  ")
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, boxes...)
}

// renderButtons renders the action buttons in a horizontal row.
func (dp *DevicePairing) renderButtons() string {
	labels := dp.buttons()
	btnWidth := 14

	normalStyle := lipgloss.NewStyle().
		Width(btnWidth).
		Align(lipgloss.Center).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(dp.theme.Border).
		Foreground(dp.theme.Dim)

	focusedStyle := lipgloss.NewStyle().
		Width(btnWidth).
		Align(lipgloss.Center).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(dp.theme.Primary).
		Foreground(dp.theme.Text).
		Bold(true)

	var rendered []string
	for i, label := range labels {
		if i == dp.buttonIdx {
			rendered = append(rendered, focusedStyle.Render(label))
		} else {
			rendered = append(rendered, normalStyle.Render(label))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
}

// formatPairCode formats a 6-digit pair key as two groups of 3 digits
// separated by a space (e.g. "123 456"), matching the PairDrop web UI format.
func formatPairCode(pairKey string) string {
	if len(pairKey) <= 3 {
		return strings.Join(strings.Split(pairKey, ""), " ")
	}
	left := strings.Join(strings.Split(pairKey[:3], ""), " ")
	right := strings.Join(strings.Split(pairKey[3:], ""), " ")
	return left + "   " + right
}
