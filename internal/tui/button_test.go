package tui

import (
	"strings"
	"testing"
)

// --- ButtonHitTest tests ---

func TestButtonHitTest_ZeroButtons(t *testing.T) {
	got := ButtonHitTest(0, 80, 10)
	if got != -1 {
		t.Errorf("ButtonHitTest(0, 80, 10) = %d, want -1", got)
	}
}

func TestButtonHitTest_SingleButton(t *testing.T) {
	// Single button: perBtn = (40 - 0) / 1 = 40, extra = 0.
	// Rendered width = 40 + 2 (borders) = 42.
	// Hit region: [0, 42).
	tests := []struct {
		name string
		x    int
		want int
	}{
		{"left edge", 0, 0},
		{"middle", 20, 0},
		{"right border", 41, 0},
		{"just past button", 42, -1},
		{"far right", 80, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ButtonHitTest(1, 40, tt.x)
			if got != tt.want {
				t.Errorf("ButtonHitTest(1, 40, %d) = %d, want %d", tt.x, got, tt.want)
			}
		})
	}
}

func TestButtonHitTest_TwoButtons(t *testing.T) {
	// 2 buttons, width=40: perBtn = (40 - 2) / 2 = 19, extra = 0.
	// Button 0: rendered width = 19 + 2 = 21, region [0, 21).
	// Gap: [21, 23).
	// Button 1: rendered width = 19 + 2 = 21, region [23, 44).
	tests := []struct {
		name string
		x    int
		want int
	}{
		{"btn0 left", 0, 0},
		{"btn0 right", 20, 0},
		{"gap start", 21, -1},
		{"gap end", 22, -1},
		{"btn1 left", 23, 1},
		{"btn1 right", 43, 1},
		{"past all", 44, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ButtonHitTest(2, 40, tt.x)
			if got != tt.want {
				t.Errorf("ButtonHitTest(2, 40, %d) = %d, want %d", tt.x, got, tt.want)
			}
		})
	}
}

func TestButtonHitTest_ThreeButtons(t *testing.T) {
	// 3 buttons, width=40: perBtn = (40 - 4) / 3 = 12, extra = 40 - 12*3 - 4 = 0.
	// Button 0: 12+2=14, [0, 14). Gap [14,16).
	// Button 1: 12+2=14, [16, 30). Gap [30,32).
	// Button 2: 12+2=14, [32, 46).
	tests := []struct {
		name string
		x    int
		want int
	}{
		{"btn0", 5, 0},
		{"gap0-1", 15, -1},
		{"btn1", 20, 1},
		{"gap1-2", 31, -1},
		{"btn2", 35, 2},
		{"past", 46, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ButtonHitTest(3, 40, tt.x)
			if got != tt.want {
				t.Errorf("ButtonHitTest(3, 40, %d) = %d, want %d", tt.x, got, tt.want)
			}
		})
	}
}

func TestButtonHitTest_ExtraWidthDistribution(t *testing.T) {
	// 3 buttons, width=41: perBtn = (41 - 4) / 3 = 12, extra = 41 - 36 - 4 = 1.
	// Button 0 gets +1: width 13+2=15, [0, 15). Gap [15,17).
	// Button 1: width 12+2=14, [17, 31). Gap [31,33).
	// Button 2: width 12+2=14, [33, 47).

	tests := []struct {
		name string
		x    int
		want int
	}{
		{"btn0 extra wide", 14, 0},
		{"gap after btn0", 16, -1},
		{"btn1 start", 17, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ButtonHitTest(3, 41, tt.x)
			if got != tt.want {
				t.Errorf("ButtonHitTest(3, 41, %d) = %d, want %d", tt.x, got, tt.want)
			}
		})
	}
}

func TestButtonHitTest_NegativeX(t *testing.T) {
	got := ButtonHitTest(2, 40, -1)
	if got != -1 {
		t.Errorf("ButtonHitTest with negative x = %d, want -1", got)
	}
}

// --- Buttons rendering tests ---

func TestButtons_Empty(t *testing.T) {
	style := NewButtonStyle()
	got := Buttons(nil, style, 40)
	if got != "" {
		t.Errorf("Buttons(nil) = %q, want empty string", got)
	}

	got = Buttons([]Button{}, style, 40)
	if got != "" {
		t.Errorf("Buttons([]) = %q, want empty string", got)
	}
}

func TestButtons_SingleButton(t *testing.T) {
	style := NewButtonStyle()
	btns := []Button{{Label: "OK", Active: true}}

	got := Buttons(btns, style, 40)
	if !strings.Contains(got, "OK") {
		t.Error("expected button label 'OK' in output")
	}
}

func TestButtons_MultipleButtons_HaveGap(t *testing.T) {
	style := NewButtonStyle()
	btns := []Button{
		{Label: "Accept", Active: true},
		{Label: "Reject", Active: false},
	}

	got := Buttons(btns, style, 60)
	if !strings.Contains(got, "Accept") {
		t.Error("expected 'Accept' in output")
	}
	if !strings.Contains(got, "Reject") {
		t.Error("expected 'Reject' in output")
	}
}

func TestButtons_DisabledButton(t *testing.T) {
	style := NewButtonStyle()
	btns := []Button{
		{Label: "Send", Active: false, Disabled: true},
	}

	got := Buttons(btns, style, 40)
	if !strings.Contains(got, "Send") {
		t.Error("expected disabled button label in output")
	}
}

// --- Button.Render tests ---

func TestButton_Render_StyleSelection(t *testing.T) {
	style := NewButtonStyle()

	tests := []struct {
		name string
		btn  Button
	}{
		{"active", Button{Label: "Click", Active: true}},
		{"inactive", Button{Label: "Click", Active: false}},
		{"disabled overrides active", Button{Label: "Click", Active: true, Disabled: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.btn.Render(style, 10)
			if got == "" {
				t.Error("expected non-empty rendered output")
			}
			// Rendered output includes ANSI sequences, so check that
			// the visible width is reasonable (at least the border chars).
			if len(got) < len(tt.btn.Label) {
				t.Errorf("rendered output shorter than label: %d < %d", len(got), len(tt.btn.Label))
			}
		})
	}
}

// --- Constants ---

func TestButtonConstants(t *testing.T) {
	if boxContentOffset != 2 {
		t.Errorf("boxContentOffset = %d, want 2", boxContentOffset)
	}
	if buttonRowHeight != 3 {
		t.Errorf("buttonRowHeight = %d, want 3", buttonRowHeight)
	}
}
