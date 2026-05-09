package transfer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDownloadDir_EnvOverride(t *testing.T) {
	t.Setenv("XDG_DOWNLOAD_DIR", "/custom/downloads")

	dir, err := DefaultDownloadDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != "/custom/downloads" {
		t.Errorf("expected /custom/downloads, got %q", dir)
	}
}

func TestDefaultDownloadDir_FallbackToHomeDownloads(t *testing.T) {
	// Clear the env var so the fallback is used.
	t.Setenv("XDG_DOWNLOAD_DIR", "")

	// Point XDG_CONFIG_HOME to a temp dir so user-dirs.dirs is not found.
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	dir, err := DefaultDownloadDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("unexpected error getting home: %v", err)
	}
	want := filepath.Join(home, "Downloads")
	if dir != want {
		t.Errorf("expected %q, got %q", want, dir)
	}
}

func TestParseXDGUserDirs(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tmpDir := t.TempDir()
	content := `# This file is written by xdg-user-dirs-update
XDG_DESKTOP_DIR="$HOME/Desktop"
XDG_DOWNLOAD_DIR="$HOME/MyDownloads"
XDG_DOCUMENTS_DIR="$HOME/Documents"
`
	if err := os.WriteFile(filepath.Join(tmpDir, "user-dirs.dirs"), []byte(content), 0o644); err != nil {
		t.Fatalf("write user-dirs.dirs: %v", err)
	}

	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	dir, err := parseXDGUserDirs()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(home, "MyDownloads")
	if dir != want {
		t.Errorf("expected %q, got %q", want, dir)
	}
}

func TestParseXDGUserDirs_NoFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	dir, err := parseXDGUserDirs()
	if err == nil && dir != "" {
		t.Errorf("expected empty dir or error for missing file, got %q", dir)
	}
}
