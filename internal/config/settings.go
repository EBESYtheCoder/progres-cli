package config

import "path/filepath"

// Settings are the user's preferences, kept apart from the session.
type Settings struct {
	Lang string `json:"lang,omitempty"`
}

// SettingsPath returns the path of settings.json.
func SettingsPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// LoadSettings reads the settings. A missing or invalid file yields defaults.
func LoadSettings() Settings {
	path, err := SettingsPath()
	if err != nil {
		return Settings{}
	}
	var s Settings
	if err := readJSON(path, &s); err != nil {
		return Settings{}
	}
	return s
}

// SaveSettings writes the settings.
func SaveSettings(s Settings) error {
	path, err := SettingsPath()
	if err != nil {
		return err
	}
	return writeJSON(path, s)
}
