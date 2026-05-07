package tui

import (
	"testing"
	"time"
)

func TestToast_New(t *testing.T) {
	toast := NewToast()
	if toast.Len() != 0 {
		t.Errorf("expected 0 items, got %d", toast.Len())
	}
}

func TestToast_Add(t *testing.T) {
	toast := NewToast()
	cmd := toast.Add("hello", RoleInfo, 5*time.Second)

	if toast.Len() != 1 {
		t.Errorf("expected 1 item, got %d", toast.Len())
	}
	if cmd == nil {
		t.Error("expected non-nil command from Add")
	}
}

func TestToast_MaxItems(t *testing.T) {
	toast := NewToast()
	for i := 0; i < 5; i++ {
		toast.Add("msg", RoleInfo, 5*time.Second)
	}

	if toast.Len() != 3 {
		t.Errorf("expected 3 items (max), got %d", toast.Len())
	}
}

func TestToast_HandleExpired(t *testing.T) {
	toast := NewToast()
	toast.Add("first", RoleInfo, 5*time.Second)
	toast.Add("second", RoleError, 5*time.Second)

	// Expire the first toast (ID 0)
	toast.HandleExpired(0)
	if toast.Len() != 1 {
		t.Errorf("expected 1 item after expiry, got %d", toast.Len())
	}

	// Expire non-existent ID
	toast.HandleExpired(999)
	if toast.Len() != 1 {
		t.Errorf("expected 1 item (no change), got %d", toast.Len())
	}
}

func TestToast_View_Empty(t *testing.T) {
	toast := NewToast()
	view := toast.View(80)
	if view != "" {
		t.Errorf("expected empty view, got %q", view)
	}
}

func TestToast_View_WithItems(t *testing.T) {
	toast := NewToast()
	toast.Add("Test message", RoleInfo, 5*time.Second)

	view := toast.View(80)
	if view == "" {
		t.Error("expected non-empty view")
	}
}

func TestToast_View_DifferentRoles(t *testing.T) {
	roles := []MessageRole{RoleInfo, RoleError, RolePeerJoined, RolePeerLeft, RoleTransfer, RoleSystem}

	for _, role := range roles {
		toast := NewToast()
		toast.Add("msg", role, 5*time.Second)
		view := toast.View(80)
		if view == "" {
			t.Errorf("expected non-empty view for role %d", role)
		}
	}
}
