package pairdrop

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func tempStorePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "gopairdrop", "paired.json")
}

func TestJSONPairedDeviceStore_LoadEmpty(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))
	devices, err := store.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if devices != nil {
		t.Fatalf("expected nil, got %v", devices)
	}
}

func TestJSONPairedDeviceStore_SaveAndLoad(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))
	devices := []PairedDevice{
		{DisplayName: "Alice", DeviceName: "Phone", RoomSecret: "secret-a", AutoAccept: true},
		{DisplayName: "Bob", DeviceName: "Laptop", RoomSecret: "secret-b"},
	}

	if err := store.Save(devices); err != nil {
		t.Fatalf("save: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if len(loaded) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(loaded))
	}
	if loaded[0].DisplayName != "Alice" || loaded[0].AutoAccept != true {
		t.Errorf("device 0 mismatch: %+v", loaded[0])
	}
	if loaded[1].DisplayName != "Bob" || loaded[1].RoomSecret != "secret-b" {
		t.Errorf("device 1 mismatch: %+v", loaded[1])
	}
}

func TestJSONPairedDeviceStore_Add(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	if err := store.Add(PairedDevice{DisplayName: "Alice", RoomSecret: "s1"}); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := store.Add(PairedDevice{DisplayName: "Bob", RoomSecret: "s2"}); err != nil {
		t.Fatalf("add: %v", err)
	}

	devices, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devices))
	}
}

func TestJSONPairedDeviceStore_AddUpdatesExisting(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	if err := store.Add(PairedDevice{DisplayName: "Alice", RoomSecret: "s1"}); err != nil {
		t.Fatalf("add: %v", err)
	}
	// Update same secret with new display name.
	if err := store.Add(PairedDevice{DisplayName: "Alice (updated)", RoomSecret: "s1", AutoAccept: true}); err != nil {
		t.Fatalf("add update: %v", err)
	}

	devices, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected 1 device (upsert), got %d", len(devices))
	}
	if devices[0].DisplayName != "Alice (updated)" {
		t.Errorf("expected updated name, got %q", devices[0].DisplayName)
	}
	if !devices[0].AutoAccept {
		t.Error("expected AutoAccept=true after update")
	}
}

func TestJSONPairedDeviceStore_Remove(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	_ = store.Add(PairedDevice{DisplayName: "Alice", RoomSecret: "s1"})
	_ = store.Add(PairedDevice{DisplayName: "Bob", RoomSecret: "s2"})

	if err := store.Remove("s1"); err != nil {
		t.Fatalf("remove: %v", err)
	}

	devices, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}
	if devices[0].RoomSecret != "s2" {
		t.Errorf("wrong device remaining: %+v", devices[0])
	}
}

func TestJSONPairedDeviceStore_RemoveNonexistent(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	_ = store.Add(PairedDevice{DisplayName: "Alice", RoomSecret: "s1"})

	if err := store.Remove("nonexistent"); err != nil {
		t.Fatalf("remove nonexistent: %v", err)
	}

	devices, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected 1 device still, got %d", len(devices))
	}
}

func TestJSONPairedDeviceStore_UpdateSecret(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	_ = store.Add(PairedDevice{DisplayName: "Alice", RoomSecret: "old-secret"})

	if err := store.UpdateSecret("old-secret", "new-secret"); err != nil {
		t.Fatalf("update secret: %v", err)
	}

	devices, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}
	if devices[0].RoomSecret != "new-secret" {
		t.Errorf("expected new-secret, got %q", devices[0].RoomSecret)
	}
	if devices[0].DisplayName != "Alice" {
		t.Errorf("display name should be preserved, got %q", devices[0].DisplayName)
	}
}

func TestJSONPairedDeviceStore_SetAutoAccept(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	_ = store.Add(PairedDevice{DisplayName: "Alice", RoomSecret: "s1"})

	if err := store.SetAutoAccept("s1", true); err != nil {
		t.Fatalf("set auto-accept: %v", err)
	}

	devices, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !devices[0].AutoAccept {
		t.Error("expected AutoAccept=true")
	}

	if err := store.SetAutoAccept("s1", false); err != nil {
		t.Fatalf("set auto-accept false: %v", err)
	}

	devices, err = store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if devices[0].AutoAccept {
		t.Error("expected AutoAccept=false")
	}
}

func TestJSONPairedDeviceStore_SetAutoAcceptNotFound(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	_ = store.Add(PairedDevice{DisplayName: "Alice", RoomSecret: "s1"})

	err := store.SetAutoAccept("nonexistent", true)
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound, got %v", err)
	}
}

func TestJSONPairedDeviceStore_Secrets(t *testing.T) {
	store := NewJSONPairedDeviceStore(tempStorePath(t))

	secrets, err := store.Secrets()
	if err != nil {
		t.Fatalf("secrets empty: %v", err)
	}
	if len(secrets) != 0 {
		t.Fatalf("expected 0 secrets, got %d", len(secrets))
	}

	_ = store.Add(PairedDevice{RoomSecret: "s1"})
	_ = store.Add(PairedDevice{RoomSecret: "s2"})

	secrets, err = store.Secrets()
	if err != nil {
		t.Fatalf("secrets: %v", err)
	}
	if len(secrets) != 2 {
		t.Fatalf("expected 2 secrets, got %d", len(secrets))
	}
	if secrets[0] != "s1" || secrets[1] != "s2" {
		t.Errorf("unexpected secrets: %v", secrets)
	}
}

func TestJSONPairedDeviceStore_CreatesDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "c", "paired.json")
	store := NewJSONPairedDeviceStore(path)

	if err := store.Save([]PairedDevice{{RoomSecret: "s1"}}); err != nil {
		t.Fatalf("save with nested dirs: %v", err)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("expected file to be created")
	}
}

func TestJSONPairedDeviceStore_FilePermissions(t *testing.T) {
	path := tempStorePath(t)
	store := NewJSONPairedDeviceStore(path)

	_ = store.Save([]PairedDevice{{RoomSecret: "s1"}})

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	perm := info.Mode().Perm()
	if perm != 0o600 {
		t.Errorf("expected file permissions 0600, got %o", perm)
	}
}

func TestDefaultStorePath(t *testing.T) {
	path, err := DefaultStorePath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path == "" {
		t.Error("expected non-empty path")
	}
	if filepath.Base(path) != "paired.json" {
		t.Errorf("expected paired.json, got %s", filepath.Base(path))
	}
}
