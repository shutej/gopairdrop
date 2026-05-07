package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configDirName = "gopairdrop"
const pairedFileName = "paired.json"

// LoadPairedDevices loads paired devices from the config directory.
func LoadPairedDevices() ([]PairedDevice, error) {
	path, err := pairedFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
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

// SavePairedDevices writes paired devices to the config directory.
func SavePairedDevices(devices []PairedDevice) error {
	path, err := pairedFilePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(devices, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}

func pairedFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, configDirName, pairedFileName), nil
}
