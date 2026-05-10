package tui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/bubbles/v2/filepicker"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// FilePickerDialogID is the unique identifier for FilePicker dialogs.
const FilePickerDialogID = "file-picker"

// FilePicker wraps bubbles/v2/filepicker with multi-file selection.
// The underlying filepicker handles directory traversal and navigation.
// This wrapper adds: space to toggle files into a selection set, 's' to confirm.
type FilePicker struct {
	theme    Theme
	peerName string
	peerID   string

	picker   filepicker.Model
	selected map[string]bool // full paths of selected files
	errMsg   string

	width  int
	height int
}

// NewFilePicker creates a new FilePicker starting from the home directory.
func NewFilePicker(theme Theme, peerID, peerName string) *FilePicker {
	fp := filepicker.New()
	fp.ShowHidden = false
	fp.ShowPermissions = false
	fp.ShowSize = true
	fp.FileAllowed = true
	fp.DirAllowed = false
	fp.AutoHeight = false
	fp.Styles.Directory = lipgloss.NewStyle().Foreground(theme.Dir)
	fp.Styles.Selected = lipgloss.NewStyle().Foreground(theme.Success)
	fp.Styles.Cursor = lipgloss.NewStyle().Foreground(theme.Primary)

	return &FilePicker{
		theme:    theme,
		peerName: peerName,
		peerID:   peerID,
		picker:   fp,
		selected: make(map[string]bool),
	}
}

// Init returns the initial command for the underlying filepicker.
func (fp *FilePicker) Init() tea.Cmd {
	return fp.picker.Init()
}

// SelectedPaths returns the currently selected file paths in sorted order.
func (fp *FilePicker) SelectedPaths() []string {
	paths := make([]string, 0, len(fp.selected))
	for p := range fp.selected {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}

// ID implements Dialog.
func (fp *FilePicker) ID() string {
	return FilePickerDialogID
}

// HandleMsg processes a tea.Msg and returns an Action (or nil).
func (fp *FilePicker) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return fp.handleKey(msg), nil
	}
	return nil, nil
}

// Update handles non-key messages for the FilePicker (window size, readDirMsg).
func (fp *FilePicker) Update(msg tea.Msg) (*FilePicker, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		fp.width = msg.Width
		fp.height = msg.Height
		fp.picker.SetHeight(fp.pickerHeight())
		return fp, nil
	}

	// Forward all other messages (including readDirMsg) to the inner picker.
	var cmd tea.Cmd
	fp.picker, cmd = fp.picker.Update(msg)
	return fp, cmd
}

// pickerHeight calculates visible lines for the inner filepicker.
func (fp *FilePicker) pickerHeight() int {
	// Count header lines inside the box content.
	headerLines := 4 // title + current dir + blank line + minimum bottom gap
	if len(fp.selected) > 0 {
		headerLines++ // selected count line
	}
	if fp.errMsg != "" {
		headerLines++ // error line
	}
	// Box borders add 2 lines.
	reserved := headerLines + 2
	h := fp.height - reserved
	if h < 3 {
		h = 3
	}
	return h
}

func (fp *FilePicker) handleKey(msg tea.KeyPressMsg) Action {
	switch msg.String() {
	case " ", "space":
		// Toggle selection of the highlighted file.
		path := fp.picker.HighlightedPath()
		if path != "" {
			if fp.selected[path] {
				delete(fp.selected, path)
			} else {
				fp.selected[path] = true
			}
		}
		return nil

	case "s":
		if len(fp.selected) > 0 {
			return ActionFileSelected{Paths: fp.SelectedPaths()}
		}
		return nil

	case "esc":
		return ActionClose{}
	}

	// Delegate navigation keys to the inner picker.
	fp.picker, _ = fp.picker.Update(msg)

	// Check if the inner picker selected a file (Enter on a file).
	// We treat this as a toggle rather than final selection.
	if fp.picker.Path != "" {
		path := fp.picker.Path
		if fp.selected[path] {
			delete(fp.selected, path)
		} else {
			fp.selected[path] = true
		}
		fp.picker.Path = "" // Reset so it doesn't re-trigger.
	}

	return nil
}

// HandleMouseClick handles a mouse click at component-relative coordinates.
// Returns an Action if the click was consumed, nil otherwise.
func (fp *FilePicker) HandleMouseClick(_, _ int) Action {
	// Mouse support is limited since the inner filepicker doesn't expose
	// click handling.
	return nil
}

// Render implements Dialog.
func (fp *FilePicker) Render(width, height int) string {
	fp.width = width
	fp.height = height
	fp.picker.SetHeight(fp.pickerHeight())
	return fp.view()
}

// view renders the FilePicker content.
func (fp *FilePicker) view() string {
	boxWidth := fp.theme.clampDialogWidth(DialogContentWidthXWide, fp.width)
	innerWidth := fp.theme.boxContentWidth(boxWidth)

	selectedStyle := lipgloss.NewStyle().Foreground(fp.theme.Success)

	var sb strings.Builder

	title := fmt.Sprintf("Send files to %s", truncate(fp.peerName, 30))
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n")

	// Selected files count.
	if len(fp.selected) > 0 {
		selLine := fmt.Sprintf("Selected: %d file", len(fp.selected))
		if len(fp.selected) != 1 {
			selLine += "s"
		}
		// List selected file basenames.
		paths := fp.SelectedPaths()
		names := make([]string, len(paths))
		for i, p := range paths {
			names[i] = filepath.Base(p)
		}
		selLine += " (" + truncate(strings.Join(names, ", "), innerWidth-len(selLine)-3) + ")"
		sb.WriteString(selectedStyle.Render(selLine) + "\n")
	}

	// Current directory.
	sb.WriteString(truncate(fp.picker.CurrentDirectory, innerWidth) + "\n\n")

	if fp.errMsg != "" {
		sb.WriteString(fp.theme.ErrorStyle.Render("Error: "+fp.errMsg) + "\n")
	}

	// Render the inner filepicker.
	fp.picker.SetHeight(fp.pickerHeight())
	sb.WriteString(fp.picker.View())

	return fp.theme.boxStyle(boxWidth).Render(sb.String())
}
