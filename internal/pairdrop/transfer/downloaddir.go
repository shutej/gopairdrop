package transfer

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// DefaultDownloadDir returns the directory where received files should be saved.
//
// Resolution order:
//  1. $XDG_DOWNLOAD_DIR (from the environment variable directly)
//  2. XDG_DOWNLOAD_DIR from ~/.config/user-dirs.dirs
//  3. $HOME/Downloads
func DefaultDownloadDir() (string, error) {
	// 1. Check the environment variable directly.
	if dir := os.Getenv("XDG_DOWNLOAD_DIR"); dir != "" {
		return dir, nil
	}

	// 2. Parse ~/.config/user-dirs.dirs for XDG_DOWNLOAD_DIR.
	if dir, err := parseXDGUserDirs(); err == nil && dir != "" {
		return dir, nil
	}

	// 3. Fall back to $HOME/Downloads.
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Downloads"), nil
}

// parseXDGUserDirs reads user-dirs.dirs and extracts XDG_DOWNLOAD_DIR.
// It checks $XDG_CONFIG_HOME first (standard on Linux), then falls back
// to os.UserConfigDir().
func parseXDGUserDirs() (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		var err error
		configDir, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	path := filepath.Join(configDir, "user-dirs.dirs")
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "#") || !strings.HasPrefix(line, "XDG_DOWNLOAD_DIR") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		val := strings.Trim(parts[1], `"`)
		val = strings.ReplaceAll(val, "$HOME", home)
		return val, nil
	}
	return "", scanner.Err()
}
