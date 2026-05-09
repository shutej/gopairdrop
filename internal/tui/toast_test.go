package tui

import (
	"testing"
)

func TestToast_New(t *testing.T) {
	toast := NewToast()
	if toast.text != "" {
		t.Errorf("expected empty text, got %q", toast.text)
	}
}

func TestToast_SetMessage(t *testing.T) {
	toast := NewToast()
	cmd := toast.SetMessage("hello", ToastInfo)

	if toast.text != "hello" {
		t.Errorf("expected text %q, got %q", "hello", toast.text)
	}
	if toast.role != ToastInfo {
		t.Errorf("expected role ToastInfo, got %d", toast.role)
	}
	if cmd == nil {
		t.Error("expected non-nil command from SetMessage")
	}
}

func TestToast_SetMessage_NewestWins(t *testing.T) {
	toast := NewToast()
	toast.SetMessage("first", ToastInfo)
	toast.SetMessage("second", ToastError)

	if toast.text != "second" {
		t.Errorf("expected text %q, got %q", "second", toast.text)
	}
	if toast.role != ToastError {
		t.Errorf("expected role ToastError, got %d", toast.role)
	}
}

func TestToast_Clear(t *testing.T) {
	toast := NewToast()
	toast.SetMessage("hello", ToastInfo)
	toast.Clear()

	if toast.text != "" {
		t.Errorf("expected empty text after Clear, got %q", toast.text)
	}
}

func TestToast_HandleExpired_MatchingSeq(t *testing.T) {
	toast := NewToast()
	toast.SetMessage("hello", ToastInfo)
	seq := toast.seq

	toast.HandleExpired(seq)
	if toast.text != "" {
		t.Errorf("expected empty text after matching HandleExpired, got %q", toast.text)
	}
}

func TestToast_HandleExpired_StaleSeq(t *testing.T) {
	toast := NewToast()
	toast.SetMessage("first", ToastInfo)
	staleSeq := toast.seq

	toast.SetMessage("second", ToastError)

	toast.HandleExpired(staleSeq)
	if toast.text != "second" {
		t.Errorf("expected stale HandleExpired to be ignored, got text %q", toast.text)
	}
}

func TestToast_Render_Empty(t *testing.T) {
	toast := NewToast()
	view := toast.Render(80)
	if view != "" {
		t.Errorf("expected empty render, got %q", view)
	}
}

func TestToast_Render_WithMessage(t *testing.T) {
	toast := NewToast()
	toast.SetTheme(DefaultTheme())
	toast.SetMessage("Test message", ToastInfo)

	view := toast.Render(80)
	if view == "" {
		t.Error("expected non-empty render")
	}
}

func TestToast_Render_DifferentRoles(t *testing.T) {
	roles := []ToastRole{ToastInfo, ToastSuccess, ToastWarning, ToastError}

	for _, role := range roles {
		toast := NewToast()
		toast.SetTheme(DefaultTheme())
		toast.SetMessage("msg", role)
		view := toast.Render(80)
		if view == "" {
			t.Errorf("expected non-empty render for role %d", role)
		}
	}
}

func TestToast_SeqIncrementsOnSetMessage(t *testing.T) {
	toast := NewToast()
	toast.SetMessage("a", ToastInfo)
	seq1 := toast.seq
	toast.SetMessage("b", ToastError)
	seq2 := toast.seq

	if seq2 <= seq1 {
		t.Errorf("expected seq to increment: seq1=%d, seq2=%d", seq1, seq2)
	}
}
