package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTransferRequest_New(t *testing.T) {
	files := []FileInfo{
		{Name: "photo.jpg", MIME: "image/jpeg", Size: 2400000},
		{Name: "doc.pdf", MIME: "application/pdf", Size: 160000},
	}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 2560000)
	if tr.peerName != "Alice" {
		t.Errorf("expected Alice, got %s", tr.peerName)
	}
	if len(tr.files) != 2 {
		t.Errorf("expected 2 files, got %d", len(tr.files))
	}
}

func TestTransferRequest_TabCycles(t *testing.T) {
	tr := NewTransferRequest(DefaultTheme(), "Alice", nil, 0)
	if tr.focusBtn != 0 {
		t.Errorf("expected initial focus 0, got %d", tr.focusBtn)
	}

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tr.focusBtn != 1 {
		t.Errorf("expected focus 1 after tab, got %d", tr.focusBtn)
	}

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tr.focusBtn != 0 {
		t.Errorf("expected focus 0 (wrap), got %d", tr.focusBtn)
	}
}

func TestTransferRequest_Accept(t *testing.T) {
	tr := NewTransferRequest(DefaultTheme(), "Alice", nil, 0)
	accepted := false
	tr.OnAccept = func() { accepted = true }
	tr.focusBtn = 0

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !accepted {
		t.Error("expected OnAccept to be called")
	}
}

func TestTransferRequest_Reject(t *testing.T) {
	tr := NewTransferRequest(DefaultTheme(), "Alice", nil, 0)
	rejected := false
	tr.OnReject = func() { rejected = true }
	tr.focusBtn = 1

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !rejected {
		t.Error("expected OnReject to be called")
	}
}

func TestTransferRequest_EscRejects(t *testing.T) {
	tr := NewTransferRequest(DefaultTheme(), "Alice", nil, 0)
	rejected := false
	tr.OnReject = func() { rejected = true }

	tr, _ = tr.handleKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !rejected {
		t.Error("expected OnReject on esc")
	}
}

func TestTransferRequest_View(t *testing.T) {
	files := []FileInfo{
		{Name: "photo.jpg", MIME: "image/jpeg", Size: 2400000},
	}
	tr := NewTransferRequest(DefaultTheme(), "Alice", files, 2400000)
	tr.width = 80
	tr.height = 24

	view := tr.View()
	if !strings.Contains(view, "Alice") {
		t.Error("view should contain peer name")
	}
	if !strings.Contains(view, "photo.jpg") {
		t.Error("view should contain file name")
	}
	if !strings.Contains(view, "ACCEPT") {
		t.Error("view should contain ACCEPT button")
	}
	if !strings.Contains(view, "REJECT") {
		t.Error("view should contain REJECT button")
	}
}
