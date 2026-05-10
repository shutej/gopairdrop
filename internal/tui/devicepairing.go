package tui

import (
	"bytes"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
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

// DevicePairing is the full device pairing component.
// In Initiate mode it shows QR code + 6-digit code + Cancel select.
// In Join mode it uses a huh.Form with a single Input for the 6-digit code.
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

	// Join mode form fields.
	form    *huh.Form
	joinKey string
	confirm bool

	// Initiate mode form fields.
	initiateForm   *huh.Form
	initiateAction string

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
	dp.buildJoinForm()
	dp.buildInitiateForm()
	return dp
}

func (dp *DevicePairing) buildInitiateForm() {
	dp.initiateAction = "cancel"
	dp.initiateForm = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Options(huh.NewOption("Cancel", "cancel")).
				Value(&dp.initiateAction),
		),
	).WithShowHelp(false)
	dp.initiateForm.SubmitCmd = nil
	dp.initiateForm.CancelCmd = nil
}

func (dp *DevicePairing) buildJoinForm() {
	dp.joinKey = ""
	dp.confirm = true
	dp.form = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Enter pairing code").
				Description("Enter the 6-digit code shown on the other device").
				Value(&dp.joinKey).
				CharLimit(pairingDigitCount).
				Validate(func(s string) error {
					if len(s) != pairingDigitCount {
						return fmt.Errorf("code must be %d digits", pairingDigitCount)
					}
					for _, c := range s {
						if c < '0' || c > '9' {
							return fmt.Errorf("digits only")
						}
					}
					return nil
				}).
				Key("pairkey"),
			huh.NewConfirm().
				Affirmative("Join").
				Negative("Cancel").
				Value(&dp.confirm).
				Key("confirm"),
		),
	).WithShowHelp(false)
	dp.form.SubmitCmd = nil
	dp.form.CancelCmd = nil
}

// SetInitiated is called when the server returns a pair key.
func (dp *DevicePairing) SetInitiated(pairKey, roomSecret string) {
	dp.mode = PairModeInitiate
	dp.pairKey = pairKey
	dp.roomSecret = roomSecret
	dp.waiting = true
	dp.error = ""
	dp.buildInitiateForm()
	dp.generateQR()
}

// SetJoinMode prepares the component for entering a pair key.
func (dp *DevicePairing) SetJoinMode() {
	dp.mode = PairModeJoin
	dp.pairKey = ""
	dp.qrString = ""
	dp.waiting = false
	dp.error = ""
	dp.buildJoinForm()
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

// Init initializes the DevicePairing component. Returns the huh form's
// init command for the current mode.
func (dp *DevicePairing) Init() tea.Cmd {
	if dp.mode == PairModeJoin {
		return dp.form.Init()
	}
	return dp.initiateForm.Init()
}

// ID implements Dialog.
func (dp *DevicePairing) ID() string {
	return DevicePairingDialogID
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (dp *DevicePairing) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		dp.width = msg.Width
		dp.height = msg.Height
		if dp.mode == PairModeJoin {
			return dp.handleJoinMsg(msg), nil
		}
		return nil, nil
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return ActionClose{}, nil
		}
	}

	if dp.mode == PairModeInitiate {
		return dp.handleInitiateMsg(msg), nil
	}

	if dp.mode == PairModeJoin {
		return dp.handleJoinMsg(msg), nil
	}

	return nil, nil
}

// Update forwards non-key messages to internal models for state management.
func (dp *DevicePairing) Update(msg tea.Msg) (*DevicePairing, tea.Cmd) {
	if dp.mode == PairModeJoin {
		m, cmd := dp.form.Update(msg)
		if f, ok := m.(*huh.Form); ok {
			dp.form = f
		}
		return dp, cmd
	}
	if dp.mode == PairModeInitiate {
		m, cmd := dp.initiateForm.Update(msg)
		if f, ok := m.(*huh.Form); ok {
			dp.initiateForm = f
		}
		return dp, cmd
	}
	return dp, nil
}

func (dp *DevicePairing) handleInitiateMsg(msg tea.Msg) Action {
	m, cmd := dp.initiateForm.Update(msg)
	if f, ok := m.(*huh.Form); ok {
		dp.initiateForm = f
	}

	for cmd != nil && dp.initiateForm.State != huh.StateCompleted && dp.initiateForm.State != huh.StateAborted {
		next := cmd()
		if next == nil {
			break
		}
		m, cmd = dp.initiateForm.Update(next)
		if f, ok := m.(*huh.Form); ok {
			dp.initiateForm = f
		}
	}

	if dp.initiateForm.State == huh.StateCompleted || dp.initiateForm.State == huh.StateAborted {
		return ActionClose{}
	}

	return nil
}

func (dp *DevicePairing) handleJoinMsg(msg tea.Msg) Action {
	m, cmd := dp.form.Update(msg)
	if f, ok := m.(*huh.Form); ok {
		dp.form = f
	}

	// Drain internal huh commands.
	for cmd != nil && dp.form.State != huh.StateCompleted && dp.form.State != huh.StateAborted {
		next := cmd()
		if next == nil {
			break
		}
		m, cmd = dp.form.Update(next)
		if f, ok := m.(*huh.Form); ok {
			dp.form = f
		}
	}

	if dp.form.State == huh.StateCompleted {
		if dp.confirm && len(dp.joinKey) == pairingDigitCount {
			return ActionJoinPairing{Key: dp.joinKey}
		}
		return ActionClose{}
	}

	if dp.form.State == huh.StateAborted {
		return ActionClose{}
	}

	return nil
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

	boxWidth := dp.theme.clampDialogWidth(DialogContentWidthMedium, dp.width)
	contentWidth := dp.theme.boxContentWidth(boxWidth)
	if dp.mode == PairModeInitiate {
		sb.WriteString(dp.viewInitiate(contentWidth))
	} else {
		sb.WriteString(dp.viewJoin())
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
		codeLine := strings.Join(strings.Split(dp.pairKey, ""), " ")
		sb.WriteString(dp.center(fmt.Sprintf("Your pairing code: %s", codeLine), contentWidth))
		sb.WriteString("\n\n")
		sb.WriteString(dp.center("Enter this code on the other device\nor scan the QR code.", contentWidth))
		sb.WriteString("\n")

		if dp.waiting {
			sb.WriteString("\n")
			sb.WriteString(dp.center("Waiting for other device...", contentWidth))
			sb.WriteString("\n")
		}
	}

	// Error
	if dp.error != "" {
		sb.WriteString("\n" + dp.center(dp.theme.ErrorStyle.Render(dp.error), contentWidth) + "\n")
	}

	sb.WriteString("\n")
	sb.WriteString(dp.initiateForm.View())

	return sb.String()
}

func (dp *DevicePairing) viewJoin() string {
	var sb strings.Builder

	// Error
	if dp.error != "" {
		sb.WriteString(dp.theme.ErrorStyle.Render(dp.error) + "\n\n")
	}

	sb.WriteString(dp.form.View())

	return sb.String()
}
