package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// FilePicker is a TUI file browser for selecting files to send.
// We use a custom implementation rather than bubbles/v2/filepicker because
// bubbles' filepicker is single-select only and we need multi-file selection
// (toggle with space, send batch with 's').
type FilePicker struct {
	theme    Theme
	peerName string
	peerID   string

	currentDir string
	entries    []os.DirEntry
	cursor     int
	selected   map[string]bool // full paths of selected files
	errMsg     string

	width  int
	height int

	OnSelect func(paths []string)
	OnCancel func()
}

// NewFilePicker creates a new FilePicker starting from the home directory.
func NewFilePicker(theme Theme, peerID, peerName string) *FilePicker {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	fp := &FilePicker{
		theme:    theme,
		peerName: peerName,
		peerID:   peerID,
		selected: make(map[string]bool),
	}
	fp.navigate(home)
	return fp
}

// navigate loads the entries in the given directory.
func (fp *FilePicker) navigate(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		fp.errMsg = err.Error()
		return
	}
	fp.currentDir = dir
	fp.entries = entries
	fp.cursor = 0
	fp.errMsg = ""
}

// Update handles messages for the FilePicker.
func (fp *FilePicker) Update(msg tea.Msg) (*FilePicker, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		fp.width = msg.Width
		fp.height = msg.Height
		return fp, nil
	case tea.KeyPressMsg:
		return fp.handleKey(msg)
	}
	return fp, nil
}

func (fp *FilePicker) handleKey(msg tea.KeyPressMsg) (*FilePicker, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if fp.cursor > 0 {
			fp.cursor--
		}
	case "down", "j":
		if fp.cursor < len(fp.entries)-1 {
			fp.cursor++
		}
	case "enter":
		if fp.cursor < len(fp.entries) {
			entry := fp.entries[fp.cursor]
			fullPath := filepath.Join(fp.currentDir, entry.Name())
			if entry.IsDir() {
				fp.navigate(fullPath)
			} else {
				// Toggle selection.
				if fp.selected[fullPath] {
					delete(fp.selected, fullPath)
				} else {
					fp.selected[fullPath] = true
				}
			}
		}
	case "backspace":
		parent := filepath.Dir(fp.currentDir)
		if parent != fp.currentDir {
			fp.navigate(parent)
		}
	case " ":
		if fp.cursor < len(fp.entries) {
			entry := fp.entries[fp.cursor]
			if !entry.IsDir() {
				fullPath := filepath.Join(fp.currentDir, entry.Name())
				if fp.selected[fullPath] {
					delete(fp.selected, fullPath)
				} else {
					fp.selected[fullPath] = true
				}
			}
		}
	case "s":
		if len(fp.selected) > 0 && fp.OnSelect != nil {
			paths := make([]string, 0, len(fp.selected))
			for p := range fp.selected {
				paths = append(paths, p)
			}
			fp.OnSelect(paths)
		}
	case "esc":
		if fp.OnCancel != nil {
			fp.OnCancel()
		}
	}
	return fp, nil
}

// View renders the FilePicker.
func (fp *FilePicker) View() string {
	const contentWidth = 54

	dirStyle := lipgloss.NewStyle().Foreground(fp.theme.Dir)
	selectedStyle := lipgloss.NewStyle().Foreground(fp.theme.Success)

	var sb strings.Builder

	title := fmt.Sprintf("Send files to %s", truncate(fp.peerName, 30))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n")

	// Selected files count
	if len(fp.selected) > 0 {
		selLine := fmt.Sprintf("Selected: %d file", len(fp.selected))
		if len(fp.selected) != 1 {
			selLine += "s"
		}
		sb.WriteString(selectedStyle.Render(selLine) + "\n")
	}

	// Current directory
	sb.WriteString(truncate(fp.currentDir, contentWidth-2) + "\n\n")

	if fp.errMsg != "" {
		sb.WriteString(fp.theme.ErrorStyle.Render("Error: "+fp.errMsg) + "\n")
	}

	// Parent directory entry
	sb.WriteString("  📁 ..\n")

	// File listing
	visibleLines := 12
	if fp.height > 10 {
		visibleLines = fp.height - 12
	}
	start := 0
	if fp.cursor >= visibleLines {
		start = fp.cursor - visibleLines + 1
	}

	for i := start; i < len(fp.entries) && i < start+visibleLines; i++ {
		entry := fp.entries[i]
		prefix := "  "
		if i == fp.cursor {
			prefix = "▸ "
		}

		fullPath := filepath.Join(fp.currentDir, entry.Name())
		name := entry.Name()

		var icon string
		if entry.IsDir() {
			icon = "📁"
			name = dirStyle.Render(name)
		} else {
			icon = "  "
			if fp.selected[fullPath] {
				icon = "✓ "
				name = selectedStyle.Render(name)
			}
		}

		line := fmt.Sprintf("%s%s %s", prefix, icon, truncate(entry.Name(), contentWidth-10))
		_ = name // styled name for future lipgloss width calculation
		sb.WriteString(line + "\n")
	}

	return fp.theme.boxStyle(contentWidth).Render(sb.String())
}
