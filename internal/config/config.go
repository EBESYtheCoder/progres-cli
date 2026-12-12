// Package config reads and writes the local session and settings files.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Dir returns the folder holding the session and settings files.
// PROGRES_CONFIG_DIR overrides it, which is useful for tests and demos.
func Dir() (string, error) {
	if override := os.Getenv("PROGRES_CONFIG_DIR"); override != "" {
		return override, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "progres-cli"), nil
}

// readJSON decodes path into v. A missing file returns os.ErrNotExist.
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return err
	}
	return nil
}

// writeJSON writes v to path with owner-only permissions.
func writeJSON(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	// Make sure an existing file with looser permissions is tightened too.
	return os.Chmod(path, 0o600)
}

// removeFile deletes path, ignoring a missing file.
func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
