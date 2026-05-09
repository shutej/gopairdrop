package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Action is the return type from Dialog.HandleMsg. The main model inspects the
// concrete type to decide what side-effect to perform (close dialog, accept
// transfer, send text, etc.). A nil Action means "nothing to do".
type Action any

// --- Action types shared across all dialogs ---

// ActionClose signals that the front dialog should be dismissed.
type ActionClose struct{}

// ActionAcceptTransfer signals that an incoming transfer should be accepted.
type ActionAcceptTransfer struct{}

// ActionRejectTransfer signals that an incoming transfer should be rejected.
type ActionRejectTransfer struct{}

// ActionFileSelected signals that the user selected files to send.
type ActionFileSelected struct{ Paths []string }

// ActionSendText signals that the user submitted text.
type ActionSendText struct{ Text string }

// ActionCopyText signals that the user copied text.
type ActionCopyText struct{ Text string }

// ActionOpenDir signals that a directory should be opened.
type ActionOpenDir struct{ Path string }

// ActionJoinPairing signals that the user submitted a pairing code.
type ActionJoinPairing struct{ Key string }

// ActionInitiatePairing signals that the user wants to start pairing.
type ActionInitiatePairing struct{}

// ActionUnpair signals that the selected paired device should be unpaired.
type ActionUnpair struct{ RoomSecret string }

// ActionToggleAutoAccept signals auto-accept toggled for a paired device.
type ActionToggleAutoAccept struct {
	RoomSecret string
	Enabled    bool
}

// ActionCreateRoom signals that the user wants to create a new public room.
type ActionCreateRoom struct{}

// ActionLeaveRoom signals that the user wants to leave the public room.
type ActionLeaveRoom struct{}

// ActionJoinRoom signals that the user wants to join a public room.
type ActionJoinRoom struct{ RoomCode string }

// Dialog is a self-contained overlay that can handle messages and render
// itself. Dialogs are managed by the Overlay stack. Only the front (last)
// dialog receives input. Dialogs return Action values; the main model
// interprets them (close, open another dialog, perform side effect).
type Dialog interface {
	// ID returns a unique identifier for this dialog instance, used by
	// CloseDialog and ContainsDialog.
	ID() string

	// HandleMsg processes a tea.Msg and returns an Action (or nil) plus an
	// optional tea.Cmd that the runtime should execute (e.g. cursor blink).
	// Only the front dialog receives messages.
	HandleMsg(msg tea.Msg) (Action, tea.Cmd)

	// Render returns the dialog content string for the given viewport size.
	// The Overlay wraps this with DrawCenter.
	Render(width, height int) string
}

// Overlay manages a stack of Dialog instances. Only the front (last) dialog
// receives messages via HandleMsg. Render draws only the front dialog,
// centered in the available area.
type Overlay struct {
	dialogs []Dialog
}

// OpenDialog pushes a dialog onto the stack. If a dialog with the same ID
// already exists, it is brought to the front instead.
func (o *Overlay) OpenDialog(dialog Dialog) {
	for i, d := range o.dialogs {
		if d.ID() == dialog.ID() {
			// Remove existing and push the new one to the front.
			o.dialogs = append(o.dialogs[:i], o.dialogs[i+1:]...)
			break
		}
	}
	o.dialogs = append(o.dialogs, dialog)
}

// CloseDialog removes the dialog with the given ID from the stack.
func (o *Overlay) CloseDialog(dialogID string) {
	for i, d := range o.dialogs {
		if d.ID() == dialogID {
			o.dialogs = append(o.dialogs[:i], o.dialogs[i+1:]...)
			return
		}
	}
}

// CloseFrontDialog removes the topmost dialog from the stack.
func (o *Overlay) CloseFrontDialog() {
	if len(o.dialogs) > 0 {
		o.dialogs = o.dialogs[:len(o.dialogs)-1]
	}
}

// BringToFront moves the dialog with the given ID to the top of the stack.
func (o *Overlay) BringToFront(dialogID string) {
	for i, d := range o.dialogs {
		if d.ID() == dialogID {
			o.dialogs = append(o.dialogs[:i], o.dialogs[i+1:]...)
			o.dialogs = append(o.dialogs, d)
			return
		}
	}
}

// HasDialogs returns true if there are any open dialogs.
func (o *Overlay) HasDialogs() bool {
	return len(o.dialogs) > 0
}

// ContainsDialog returns true if a dialog with the given ID is in the stack.
func (o *Overlay) ContainsDialog(dialogID string) bool {
	for _, d := range o.dialogs {
		if d.ID() == dialogID {
			return true
		}
	}
	return false
}

// FrontDialog returns the topmost dialog, or nil if the stack is empty.
func (o *Overlay) FrontDialog() Dialog {
	if len(o.dialogs) == 0 {
		return nil
	}
	return o.dialogs[len(o.dialogs)-1]
}

// HandleMsg routes the message to the front (topmost) dialog only.
// Returns the Action and tea.Cmd from the front dialog, or nil if the stack is empty.
func (o *Overlay) HandleMsg(msg tea.Msg) (Action, tea.Cmd) {
	if len(o.dialogs) == 0 {
		return nil, nil
	}
	return o.dialogs[len(o.dialogs)-1].HandleMsg(msg)
}

// Render returns the front dialog's content centered in the given area.
// Returns an empty string if there are no dialogs.
func (o *Overlay) Render(width, height int) string {
	if len(o.dialogs) == 0 {
		return ""
	}
	content := o.dialogs[len(o.dialogs)-1].Render(width, height)
	return DrawCenter(content, width, height)
}

// DrawCenter centers a rendered string horizontally and vertically within
// the given dimensions.
func DrawCenter(content string, width, height int) string {
	lines := strings.Split(content, "\n")
	contentHeight := len(lines)

	// Vertical centering: add top padding.
	topPad := 0
	if height > contentHeight {
		topPad = (height - contentHeight) / 2
	}

	// Horizontal centering: find max line width and pad each line.
	maxLineWidth := 0
	for _, line := range lines {
		w := lipgloss.Width(line)
		if w > maxLineWidth {
			maxLineWidth = w
		}
	}

	leftPad := 0
	if width > maxLineWidth {
		leftPad = (width - maxLineWidth) / 2
	}

	var sb strings.Builder
	padding := strings.Repeat(" ", leftPad)

	for i := 0; i < topPad; i++ {
		sb.WriteString("\n")
	}
	for i, line := range lines {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(padding)
		sb.WriteString(line)
	}

	return sb.String()
}
