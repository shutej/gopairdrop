package tui

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// ansiEscape strips ANSI escape sequences for test assertions.
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiEscape.ReplaceAllString(s, "")
}

func TestTextReceive_New(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "Hello world")
	if tr.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", tr.peerName)
	}
	if tr.text != "Hello world" {
		t.Errorf("expected 'Hello world', got %q", tr.text)
	}
}

func TestTextReceive_TabCycles(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hi")

	tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if tr.focusBtn != 1 {
		t.Errorf("expected focus 1, got %d", tr.focusBtn)
	}

	tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyTab})
	if tr.focusBtn != 0 {
		t.Errorf("expected focus 0 (wrap), got %d", tr.focusBtn)
	}
}

func TestTextReceive_Close(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hi")

	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTextReceive_Copy(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hello")

	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: 'c'})
	copyText, ok := action.(ActionCopyText)
	if !ok {
		t.Errorf("expected ActionCopyText, got %T", action)
	}
	if copyText.Text != "hello" {
		t.Errorf("expected 'hello', got %q", copyText.Text)
	}
}

func TestTextReceive_CopyViaButton(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hello")
	tr.focusBtn = 1

	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEnter})
	copyText, ok := action.(ActionCopyText)
	if !ok {
		t.Errorf("expected ActionCopyText, got %T", action)
	}
	if copyText.Text != "hello" {
		t.Errorf("expected 'hello', got %q", copyText.Text)
	}
}

func TestTextReceive_EscCloses(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hi")

	action, _ := tr.HandleMsg(tea.KeyPressMsg{Code: tea.KeyEsc})
	if _, ok := action.(ActionClose); !ok {
		t.Errorf("expected ActionClose, got %T", action)
	}
}

func TestTextReceive_Render(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "Hello world")
	view := tr.Render(80, 24)

	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "CLOSE") {
		t.Error("view should contain CLOSE button")
	}
	if !strings.Contains(view, "COPY") {
		t.Error("view should contain COPY button")
	}
}

func TestTextReceive_CopiedFeedback(t *testing.T) {
	tr := NewTextReceive(DefaultTheme(), "Alice", "hello")

	// Before copy, button says COPY.
	view := tr.Render(80, 24)
	if strings.Contains(view, "COPIED!") {
		t.Error("view should not contain COPIED! before copy action")
	}

	// After copy, button says COPIED!
	tr.HandleMsg(tea.KeyPressMsg{Code: 'c'})
	view = tr.Render(80, 24)
	if !strings.Contains(view, "COPIED!") {
		t.Error("view should contain COPIED! after copy action")
	}
}

func TestTextReceive_URLHighlighting(t *testing.T) {
	text := "Check out https://example.com for more info"
	tr := NewTextReceive(DefaultTheme(), "Alice", text)

	// The original text should be preserved for clipboard copy.
	if tr.text != text {
		t.Errorf("raw text should be preserved, got %q", tr.text)
	}

	// Set viewport dimensions so it renders content.
	tr.viewport.SetWidth(80)
	tr.viewport.SetHeight(10)

	// The viewport content, after stripping ANSI escapes, should contain the URL.
	vpContent := stripANSI(tr.viewport.View())
	if !strings.Contains(vpContent, "example.com") {
		t.Error("viewport should contain URL text")
	}
}

func TestHighlightURLs(t *testing.T) {
	theme := DefaultTheme()

	tests := []struct {
		name     string
		input    string
		wantURLs []string
	}{
		{
			name:     "no URLs",
			input:    "plain text",
			wantURLs: nil,
		},
		{
			name:     "single HTTP URL",
			input:    "visit http://example.com today",
			wantURLs: []string{"example.com"},
		},
		{
			name:     "single HTTPS URL",
			input:    "go to https://example.com/path?q=1",
			wantURLs: []string{"example.com/path?q=1"},
		},
		{
			name:     "multiple URLs",
			input:    "see https://a.com and http://b.org",
			wantURLs: []string{"a.com", "b.org"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := highlightURLs(tt.input, theme)
			// Strip ANSI to check text content (lipgloss adds per-character escapes).
			stripped := stripANSI(result)
			for _, u := range tt.wantURLs {
				if !strings.Contains(stripped, u) {
					t.Errorf("expected stripped result to contain %q, got %q", u, stripped)
				}
			}
			// If no URLs, output should equal input.
			if len(tt.wantURLs) == 0 && result != tt.input {
				t.Errorf("expected no change for plain text, got %q", result)
			}
			// If URLs present, output should differ from input (has ANSI escapes).
			if len(tt.wantURLs) > 0 && result == tt.input {
				t.Error("expected URLs to be styled (different from input)")
			}
		})
	}
}

func TestTextReceive_ScrollKeys(t *testing.T) {
	// Create with enough text to be scrollable.
	longText := strings.Repeat("line\n", 50)
	tr := NewTextReceive(DefaultTheme(), "Bob", longText)
	// Set viewport size so scrolling is possible.
	tr.viewport.SetWidth(40)
	tr.viewport.SetHeight(5)
	tr.viewport.SetContent(highlightURLs(longText, tr.theme))

	// up/down/pgup/pgdown should be passed to viewport without error.
	for _, key := range []rune{tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown} {
		tr.HandleMsg(tea.KeyPressMsg{Code: key})
	}
}

func TestURLPattern(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"no url here", nil},
		{"http://example.com", []string{"http://example.com"}},
		{"https://example.com/path", []string{"https://example.com/path"}},
		{"text https://a.com and https://b.org end", []string{"https://a.com", "https://b.org"}},
		{"ftp://nope.com", nil},
		{"https://example.com/path?q=hello&x=1#frag", []string{"https://example.com/path?q=hello&x=1#frag"}},
	}
	for _, tt := range tests {
		matches := urlPattern.FindAllString(tt.input, -1)
		if len(tt.want) == 0 {
			if len(matches) != 0 {
				t.Errorf("input %q: expected no matches, got %v", tt.input, matches)
			}
			continue
		}
		if len(matches) != len(tt.want) {
			t.Errorf("input %q: expected %d matches, got %d: %v", tt.input, len(tt.want), len(matches), matches)
			continue
		}
		for i, want := range tt.want {
			if matches[i] != want {
				t.Errorf("input %q: match[%d] = %q, want %q", tt.input, i, matches[i], want)
			}
		}
	}
}
