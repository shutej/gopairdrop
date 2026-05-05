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

// NewButtonStyle creates a ButtonStyle matching the PairDrop web UI aesthetic.
func NewButtonStyle() ButtonStyle {
	darkGray := lipgloss.Color("236")
	mutedGray := lipgloss.Color("250")
	dimGray := lipgloss.Color("238")
	blue := lipgloss.Color("57")
	white := lipgloss.Color("15")

	return ButtonStyle{
		ActiveStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(darkGray).
			Background(blue).
			Foreground(white).
			Padding(0, 2).
			Align(lipgloss.Center).
			AlignVertical(lipgloss.Center),
		InactiveStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(darkGray).
			Background(darkGray).
			Foreground(mutedGray).
			Padding(0, 2).
			Align(lipgloss.Center).
			AlignVertical(lipgloss.Center),
		DisabledStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(darkGray).
			Background(darkGray).
			Foreground(dimGray).
			Padding(0, 2).
			Align(lipgloss.Center).
			AlignVertical(lipgloss.Center),
	}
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
