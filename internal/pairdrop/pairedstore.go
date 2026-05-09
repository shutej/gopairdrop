package pairdrop

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// ErrDeviceNotFound is returned when no paired device matches the given room secret.
var ErrDeviceNotFound = errors.New("paired device not found")

// PairedDevice describes a permanently paired device with its room secret.
type PairedDevice struct {
	DisplayName string `json:"displayName"`
	DeviceName  string `json:"deviceName"`
	RoomSecret  string `json:"roomSecret"`
	AutoAccept  bool   `json:"autoAccept"`
}

// PairedDeviceStore is the persistence interface for paired device room secrets.
// Implementations handle loading and saving the device list. The store is safe
// for concurrent use.
type PairedDeviceStore interface {
	// Load returns all stored paired devices.
	Load() ([]PairedDevice, error)

	// Save persists the full list of paired devices, replacing any previous data.
	Save(devices []PairedDevice) error

	// Add persists a new paired device. If a device with the same room secret
	// already exists, it is updated.
	Add(device PairedDevice) error

	// Remove deletes the paired device with the given room secret.
	Remove(roomSecret string) error

	// UpdateSecret replaces oldSecret with newSecret across all stored devices.
	UpdateSecret(oldSecret, newSecret string) error

	// SetAutoAccept updates the auto-accept flag for the device with the given
	// room secret.
	SetAutoAccept(roomSecret string, enabled bool) error

	// Secrets returns just the room secret strings (for sending to the server).
	Secrets() ([]string, error)
}

// JSONPairedDeviceStore persists paired devices as a JSON array in a file.
type JSONPairedDeviceStore struct {
	path string
	mu   sync.Mutex
}

// NewJSONPairedDeviceStore creates a store that reads/writes the given file path.
// The parent directory is created on first write if it does not exist.
func NewJSONPairedDeviceStore(path string) *JSONPairedDeviceStore {
	return &JSONPairedDeviceStore{path: path}
}

// DefaultStorePath returns the default path for paired device storage:
// ~/.config/gopairdrop/paired.json (or the OS-appropriate config directory).
func DefaultStorePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "gopairdrop", "paired.json"), nil
}

func (s *JSONPairedDeviceStore) Load() ([]PairedDevice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.loadLocked()
}

func (s *JSONPairedDeviceStore) Save(devices []PairedDevice) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.saveLocked(devices)
}

func (s *JSONPairedDeviceStore) Add(device PairedDevice) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	devices, err := s.loadLocked()
	if err != nil {
		return err
	}

	// Update existing or append.
	found := false
	for i, d := range devices {
		if d.RoomSecret == device.RoomSecret {
			devices[i] = device
			found = true
			break
		}
	}
	if !found {
		devices = append(devices, device)
	}

	return s.saveLocked(devices)
}

func (s *JSONPairedDeviceStore) Remove(roomSecret string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	devices, err := s.loadLocked()
	if err != nil {
		return err
	}

	filtered := devices[:0]
	for _, d := range devices {
		if d.RoomSecret != roomSecret {
			filtered = append(filtered, d)
		}
	}

	return s.saveLocked(filtered)
}

func (s *JSONPairedDeviceStore) UpdateSecret(oldSecret, newSecret string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	devices, err := s.loadLocked()
	if err != nil {
		return err
	}

	for i, d := range devices {
		if d.RoomSecret == oldSecret {
			devices[i].RoomSecret = newSecret
			break
		}
	}

	return s.saveLocked(devices)
}

func (s *JSONPairedDeviceStore) SetAutoAccept(roomSecret string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	devices, err := s.loadLocked()
	if err != nil {
		return err
	}

	for i, d := range devices {
		if d.RoomSecret == roomSecret {
			devices[i].AutoAccept = enabled
			return s.saveLocked(devices)
		}
	}

	return ErrDeviceNotFound
}

func (s *JSONPairedDeviceStore) Secrets() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	devices, err := s.loadLocked()
	if err != nil {
		return nil, err
	}

	secrets := make([]string, len(devices))
	for i, d := range devices {
		secrets[i] = d.RoomSecret
	}
	return secrets, nil
}

// loadLocked reads the file. Returns nil, nil if the file does not exist.
// Caller must hold s.mu.
func (s *JSONPairedDeviceStore) loadLocked() ([]PairedDevice, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var devices []PairedDevice
	if err := json.Unmarshal(data, &devices); err != nil {
		return nil, err
	}
	return devices, nil
}

// saveLocked writes the device list to disk atomically, creating parent
// directories as needed. It writes to a temporary file in the same directory
// and renames it into place so a crash mid-write cannot corrupt the store.
//
// The mutex is held for the entire I/O. The file is small (a handful of JSON
// entries) so the contention window is negligible, and releasing the lock
// between marshal and rename would allow concurrent callers to interleave
// writes to the same temp file.
// Caller must hold s.mu.
func (s *JSONPairedDeviceStore) saveLocked(devices []PairedDevice) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(devices, "", "  ")
	if err != nil {
		return err
	}

	// Write to a temp file in the same directory so os.Rename is always
	// an atomic same-filesystem operation.
	tmp, err := os.CreateTemp(dir, ".paired-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()

	// Clean up the temp file on any failure path.
	success := false
	defer func() {
		if !success {
			os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, s.path); err != nil {
		return err
	}
	success = true
	return nil
}
