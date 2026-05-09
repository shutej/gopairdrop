package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// ButtonStyle holds the styling for a button.
type ButtonStyle struct {
	ActiveStyle   lipgloss.Style
	InactiveStyle lipgloss.Style
	DisabledStyle lipgloss.Style
}

// NewButtonStyle creates a ButtonStyle from DefaultTheme. Prefer using
// Theme.Buttons directly when a Theme is available.
func NewButtonStyle() ButtonStyle {
	return DefaultTheme().Buttons
}

// Button represents a clickable UI button.
type Button struct {
	Label    string
	Active   bool
	Disabled bool
}

// Render renders the button as a styled string.
func (b Button) Render(style ButtonStyle, width int) string {
	var s lipgloss.Style
	if b.Disabled {
		s = style.DisabledStyle
	} else if b.Active {
		s = style.ActiveStyle
	} else {
		s = style.InactiveStyle
	}

	s = s.Width(width)
	return s.Render(b.Label)
}

// ButtonHitTest checks which button (if any) was clicked given the X position
// within the button row. Returns the button index (0-based) or -1 if no button
// was hit. The parameters match those passed to Buttons() for rendering.
func ButtonHitTest(btnCount, width, x int) int {
	if btnCount == 0 {
		return -1
	}

	perBtn := (width - 2*(btnCount-1)) / btnCount
	extra := width - perBtn*btnCount - 2*(btnCount-1)

	offset := 0
	for i := 0; i < btnCount; i++ {
		w := perBtn
		if i < extra {
			w++
		}
		// Button i occupies columns [offset, offset+w).
		// The button has a RoundedBorder adding 1 char on each side,
		// plus padding of (0,2). Total rendered width = w + border(2).
		// But lipgloss Width sets the content width, and the border is
		// added outside. So the rendered button width is w + 2 (borders).
		btnWidth := w + 2 // +2 for left/right border chars
		if x >= offset && x < offset+btnWidth {
			return i
		}
		offset += btnWidth
		if i < btnCount-1 {
			offset += 2 // gap between buttons
		}
	}
	return -1
}

// DialogButtonHitTest determines which button (if any) was clicked inside a
// rendered dialog view. It counts newlines in view to find the total height,
// locates the button zone at the bottom (offset by bottomLines trailing lines
// such as box borders), adjusts x by xOffset (e.g. boxContentOffset for
// boxed dialogs), and delegates to ButtonHitTest.
// Returns the 0-based button index, or -1 if no button was hit.
func DialogButtonHitTest(view string, btnCount, btnWidth, x, y, xOffset, bottomLines int) int {
	totalHeight := strings.Count(view, "\n") + 1
	btnZoneStart := totalHeight - bottomLines - buttonRowHeight
	if y < btnZoneStart || y >= btnZoneStart+buttonRowHeight {
		return -1
	}
	return ButtonHitTest(btnCount, btnWidth, x-xOffset)
}

// boxContentOffset is the column offset from the left edge of a boxStyle box
// to the start of content inside it. boxStyle uses RoundedBorder (1 char) +
// Padding(0,1) (1 char) = 2 chars.
const boxContentOffset = 2

// buttonRowHeight is the number of lines a rendered button row occupies.
// Each button uses RoundedBorder (1 top + 1 content + 1 bottom = 3 lines).
const buttonRowHeight = 3

// DialogContentWidth is the standard content width for dialog boxes
// (transfer request, transfer complete, transfer progress, text receive).
const DialogContentWidth = 44

// DialogContentWidthWide is the wider content width used by dialogs that
// need more horizontal space (public room, text send).
const DialogContentWidthWide = 50

// Buttons renders a row of buttons.
func Buttons(btns []Button, style ButtonStyle, width int) string {
	if len(btns) == 0 {
		return ""
	}

	// Calculate spacing: 2 chars between buttons
	perBtn := (width - 2*(len(btns)-1)) / len(btns)
	extra := width - perBtn*len(btns) - 2*(len(btns)-1)

	var sb strings.Builder
	for i, btn := range btns {
		w := perBtn
		if i < extra {
			w++
		}
		sb.WriteString(btn.Render(style, w))
		if i < len(btns)-1 {
			sb.WriteString("  ")
		}
	}

	return sb.String()
}
