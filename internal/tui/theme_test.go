package tui

import (
	"fmt"
	"image/color"
	"testing"
)

func TestDefaultTheme_SemanticColorsAreSet(t *testing.T) {
	theme := DefaultTheme()

	colors := map[string]color.Color{
		"Primary":  theme.Primary,
		"Success":  theme.Success,
		"Error":    theme.Error,
		"Warning":  theme.Warning,
		"Transfer": theme.Transfer,
		"Dir":      theme.Dir,
		"Text":     theme.Text,
		"Dim":      theme.Dim,
	}

	for name, c := range colors {
		if c == nil {
			t.Errorf("DefaultTheme().%s should not be nil", name)
		}
	}
}

func TestDefaultTheme_SemanticColorsAreDistinct(t *testing.T) {
	theme := DefaultTheme()

	// The semantic colors should all be distinct from each other.
	colors := map[string]color.Color{
		"Primary":  theme.Primary,
		"Success":  theme.Success,
		"Error":    theme.Error,
		"Warning":  theme.Warning,
		"Transfer": theme.Transfer,
		"Dir":      theme.Dir,
	}

	seen := make(map[string]string) // color string → field name
	for name, c := range colors {
		key := colorKey(c)
		if prev, ok := seen[key]; ok {
			t.Errorf("DefaultTheme().%s and %s have the same color %s", name, prev, key)
		}
		seen[key] = name
	}
}

func TestDefaultTheme_ButtonStylesAreSet(t *testing.T) {
	theme := DefaultTheme()

	// Verify all three button styles render without panic.
	btn := Button{Label: "Test", Active: true}
	got := btn.Render(theme.Buttons, 10)
	if got == "" {
		t.Error("ActiveStyle button rendered empty")
	}

	btn.Active = false
	got = btn.Render(theme.Buttons, 10)
	if got == "" {
		t.Error("InactiveStyle button rendered empty")
	}

	btn.Disabled = true
	got = btn.Render(theme.Buttons, 10)
	if got == "" {
		t.Error("DisabledStyle button rendered empty")
	}
}

func TestDefaultTheme_QRCharsAreSet(t *testing.T) {
	theme := DefaultTheme()

	if theme.QRBlackChar == "" {
		t.Error("QRBlackChar should not be empty")
	}
	if theme.QRWhiteChar == "" {
		t.Error("QRWhiteChar should not be empty")
	}
	if theme.QRBlackChar == theme.QRWhiteChar {
		t.Error("QRBlackChar and QRWhiteChar should be visually distinct")
	}
}

func TestDefaultTheme_PreBuiltStylesRender(t *testing.T) {
	theme := DefaultTheme()

	tests := []struct {
		name   string
		render func() string
	}{
		{"TitleStyle", func() string { return theme.TitleStyle.Render("title") }},
		{"ErrorStyle", func() string { return theme.ErrorStyle.Render("error") }},
		{"DimStyle", func() string { return theme.DimStyle.Render("dim") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.render()
			if got == "" {
				t.Errorf("%s rendered empty string", tt.name)
			}
		})
	}
}

func TestTheme_RoleColor(t *testing.T) {
	theme := DefaultTheme()

	tests := []struct {
		role MessageRole
		want color.Color
	}{
		{RoleError, theme.Error},
		{RolePeerJoined, theme.Success},
		{RolePeerLeft, theme.Warning},
		{RoleTransfer, theme.Transfer},
		{RoleSystem, theme.Dim},
		{RoleInfo, theme.Text},        // default case
		{MessageRole(99), theme.Text}, // unknown role falls through to default
	}

	for _, tt := range tests {
		t.Run(roleString(tt.role), func(t *testing.T) {
			got := theme.roleColor(tt.role)
			if got != tt.want {
				t.Errorf("roleColor(%d) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestTheme_ToastRoleColor(t *testing.T) {
	theme := DefaultTheme()

	tests := []struct {
		role ToastRole
		want color.Color
	}{
		{ToastSuccess, theme.Success},
		{ToastWarning, theme.Warning},
		{ToastError, theme.Error},
		{ToastInfo, theme.Text},     // default case
		{ToastRole(99), theme.Text}, // unknown role falls through to default
	}

	for _, tt := range tests {
		t.Run(toastRoleString(tt.role), func(t *testing.T) {
			got := theme.toastRoleColor(tt.role)
			if got != tt.want {
				t.Errorf("toastRoleColor(%d) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestTheme_BoxStyle(t *testing.T) {
	theme := DefaultTheme()

	tests := []struct {
		name  string
		width int
	}{
		{"narrow", 20},
		{"medium", 40},
		{"wide", 80},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := theme.boxStyle(tt.width)
			rendered := s.Render("content")
			if rendered == "" {
				t.Errorf("boxStyle(%d) rendered empty string", tt.width)
			}
		})
	}
}

// --- helpers ---

func colorKey(c color.Color) string {
	r, g, b, a := c.RGBA()
	return fmt.Sprintf("%d-%d-%d-%d", r, g, b, a)
}

func roleString(r MessageRole) string {
	switch r {
	case RoleInfo:
		return "RoleInfo"
	case RoleError:
		return "RoleError"
	case RolePeerJoined:
		return "RolePeerJoined"
	case RolePeerLeft:
		return "RolePeerLeft"
	case RoleTransfer:
		return "RoleTransfer"
	case RoleSystem:
		return "RoleSystem"
	default:
		return "unknown"
	}
}

func toastRoleString(r ToastRole) string {
	switch r {
	case ToastInfo:
		return "ToastInfo"
	case ToastSuccess:
		return "ToastSuccess"
	case ToastWarning:
		return "ToastWarning"
	case ToastError:
		return "ToastError"
	default:
		return "unknown"
	}
}
