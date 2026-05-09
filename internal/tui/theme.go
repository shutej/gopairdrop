package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Dialog box widths passed to boxStyle. In lipgloss v2 Width includes
// borders and padding, so use Theme.boxContentWidth to get the usable
// inner content area.
const (
	// DialogContentWidth is the standard width (transfer request/complete/progress, text receive).
	DialogContentWidth = 44

	// DialogContentWidthMedium is used by mid-size dialogs (paired devices, device pairing).
	DialogContentWidthMedium = 48

	// DialogContentWidthWide is used by dialogs needing more space (public room, text send).
	DialogContentWidthWide = 50

	// DialogContentWidthXWide is the widest dialog size (file picker).
	DialogContentWidthXWide = 54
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

	// Discovery status colors (matching PairDrop web UI).
	NetworkBlue color.Color // "on this network" discovery badge
	RoomYellow  color.Color // "in room XXXXX" discovery badge

	// Foreground colors.
	Text color.Color // Primary foreground (bright)
	Dim  color.Color // Muted/secondary text

	// Border color.
	Border color.Color // Box/input borders

	// QR code rendering characters consumed by qrterminal. Built via lipgloss
	// so they adapt to terminal capabilities. Kept in the theme so the choice
	// of foreground/background is overridable.
	QRBlackChar string // Renders QR "module" (dark square)
	QRWhiteChar string // Renders QR "background" (light square)

	// Pre-built reusable styles derived from the colors above.
	TitleStyle lipgloss.Style
	ErrorStyle lipgloss.Style
	DimStyle   lipgloss.Style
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

	t.NetworkBlue = lipgloss.Color("#4285f4") // PairDrop web "on this network" blue
	t.RoomYellow = lipgloss.Color("#e8a218")  // PairDrop web "in room" golden yellow

	t.Text = lipgloss.Color("15") // Bright white
	t.Dim = lipgloss.Color("8")   // Gray

	t.Border = lipgloss.Color("236") // Dark gray

	// QR code characters: inverted so QR modules (black) render as white
	// background for high contrast against typical dark terminal backgrounds.
	t.QRBlackChar = lipgloss.NewStyle().Background(lipgloss.Color("15")).Render("  ") // white bg
	t.QRWhiteChar = lipgloss.NewStyle().Background(lipgloss.Color("0")).Render("  ")  // black bg

	// Pre-built styles.
	t.TitleStyle = lipgloss.NewStyle().Bold(true)
	t.ErrorStyle = lipgloss.NewStyle().Foreground(t.Error)
	t.DimStyle = lipgloss.NewStyle().Foreground(t.Dim)

	return t
}

// boxStyle returns a lipgloss.Style for a bordered box with the given width,
// using the theme's border color. Width includes padding and borders in
// lipgloss v2, so use boxContentWidth to get the usable inner width.
func (t Theme) boxStyle(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Width(width).
		Padding(0, 1)
}

// boxContentWidth returns the usable inner content width for a box of the
// given total width. In lipgloss v2, Width includes padding and borders,
// so the content area is width minus the horizontal frame size.
func (t Theme) boxContentWidth(width int) int {
	return width - t.boxStyle(width).GetHorizontalFrameSize()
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

// toastRoleColor returns the theme color for a toast role.
func (t Theme) toastRoleColor(role ToastRole) color.Color {
	switch role {
	case ToastSuccess:
		return t.Success
	case ToastWarning:
		return t.Warning
	case ToastError:
		return t.Error
	default:
		return t.Text
	}
}
