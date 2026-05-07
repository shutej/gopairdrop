package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Theme centralizes all color and style definitions for the PairDrop TUI.
// Components read colors from this struct rather than defining literals inline.
// Pass a custom Theme to override the default dark palette.
type Theme struct {
	// Semantic colors.
	Primary  color.Color // Active/accent elements (buttons, selections)
	Success  color.Color // Peer joined, file selected, success toasts
	Error    color.Color // Error messages, error toasts
	Warning  color.Color // Peer left, caution indicators
	Transfer color.Color // Transfer-related messages and toasts
	Dir      color.Color // Directory names in file browser

	// Foreground colors.
	Text color.Color // Primary foreground (bright)
	Dim  color.Color // Muted/secondary text

	// Border and button colors.
	Border           color.Color // Box/input borders
	ButtonFg         color.Color // Inactive button foreground
	ButtonDisabledFg color.Color // Disabled button foreground

	// QR code rendering characters. These are raw ANSI escape strings consumed
	// by qrterminal, not lipgloss colors. They are kept in the theme so the
	// choice of foreground/background is overridable.
	QRBlackChar string // Renders QR "module" (dark square)
	QRWhiteChar string // Renders QR "background" (light square)

	// Pre-built reusable styles derived from the colors above.
	TitleStyle lipgloss.Style
	ErrorStyle lipgloss.Style
	DimStyle   lipgloss.Style
	Buttons    ButtonStyle
}

// DefaultTheme returns the standard PairDrop dark theme.
func DefaultTheme() Theme {
	var t Theme

	// Semantic colors using ANSI 256 codes for broad terminal compatibility.
	t.Primary = lipgloss.Color("57") // Purple/indigo
	t.Success = lipgloss.Color("2")  // Green
	t.Error = lipgloss.Color("1")    // Red
	t.Warning = lipgloss.Color("3")  // Yellow
	t.Transfer = lipgloss.Color("5") // Magenta
	t.Dir = lipgloss.Color("4")      // Blue

	t.Text = lipgloss.Color("15") // Bright white
	t.Dim = lipgloss.Color("8")   // Gray

	t.Border = lipgloss.Color("236") // Dark gray
	t.ButtonFg = lipgloss.Color("250")
	t.ButtonDisabledFg = lipgloss.Color("238")

	// QR code characters: inverted so QR modules (black) render as white
	// background for high contrast against typical dark terminal backgrounds.
	t.QRBlackChar = "\033[47m  \033[0m" // white bg (qrterminal.WHITE)
	t.QRWhiteChar = "\033[40m  \033[0m" // black bg (qrterminal.BLACK)

	// Pre-built styles.
	t.TitleStyle = lipgloss.NewStyle().Bold(true)
	t.ErrorStyle = lipgloss.NewStyle().Foreground(t.Error)
	t.DimStyle = lipgloss.NewStyle().Foreground(t.Dim)
	t.Buttons = ButtonStyle{
		ActiveStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(t.Border).
			Background(t.Primary).
			Foreground(t.Text).
			Padding(0, 2).
			Align(lipgloss.Center).
			AlignVertical(lipgloss.Center),
		InactiveStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(t.Border).
			Background(t.Border).
			Foreground(t.ButtonFg).
			Padding(0, 2).
			Align(lipgloss.Center).
			AlignVertical(lipgloss.Center),
		DisabledStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(t.Border).
			Background(t.Border).
			Foreground(t.ButtonDisabledFg).
			Padding(0, 2).
			Align(lipgloss.Center).
			AlignVertical(lipgloss.Center),
	}

	return t
}

// boxStyle returns a lipgloss.Style for a bordered box with the given width,
// using the theme's border color.
func (t Theme) boxStyle(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Width(width).
		Padding(0, 1)
}

// roleColor returns the theme color for a message role.
func (t Theme) roleColor(role MessageRole) color.Color {
	switch role {
	case RoleError:
		return t.Error
	case RolePeerJoined:
		return t.Success
	case RolePeerLeft:
		return t.Warning
	case RoleTransfer:
		return t.Transfer
	case RoleSystem:
		return t.Dim
	default:
		return t.Text
	}
}
