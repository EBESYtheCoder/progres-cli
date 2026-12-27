package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDirOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PROGRES_CONFIG_DIR", dir)
	got, err := Dir()
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	if got != dir {
		t.Errorf("Dir = %q, want %q", got, dir)
	}
}

func TestSessionRoundTrip(t *testing.T) {
	t.Setenv("PROGRES_CONFIG_DIR", t.TempDir())

	if _, err := LoadSession(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("LoadSession on missing file: err = %v, want ErrNotExist", err)
	}

	if err := SaveSession(Session{Token: "secret-token"}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	sess, err := LoadSession()
	if err != nil {
		t.Fatalf("LoadSession: %v", err)
	}
	if sess.Token != "secret-token" {
		t.Errorf("token = %q", sess.Token)
	}

	path, err := SessionPath()
	if err != nil {
		t.Fatalf("SessionPath: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat session: %v", err)
	}
	// Windows reports 0666 for any writable file instead of POSIX mode bits,
	// so the 0600 check only means something on Unix.
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("session file mode = %o, want 600", perm)
		}
	}

	if err := ClearSession(); err != nil {
		t.Fatalf("ClearSession: %v", err)
	}
	if _, err := LoadSession(); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("session still present after ClearSession: %v", err)
	}
	if err := ClearSession(); err != nil {
		t.Errorf("second ClearSession: %v", err)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	t.Setenv("PROGRES_CONFIG_DIR", t.TempDir())

	if got := LoadSettings(); got.Lang != "" {
		t.Errorf("default settings = %+v", got)
	}
	if err := SaveSettings(Settings{Lang: "fr"}); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	if got := LoadSettings(); got.Lang != "fr" {
		t.Errorf("LoadSettings = %+v, want lang fr", got)
	}

	path, err := SettingsPath()
	if err != nil {
		t.Fatalf("SettingsPath: %v", err)
	}
	if filepath.Base(path) != "settings.json" {
		t.Errorf("settings path = %q", path)
	}

	// A corrupt settings file falls back to defaults.
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings(); got.Lang != "" {
		t.Errorf("corrupt settings = %+v, want zero", got)
	}
}
