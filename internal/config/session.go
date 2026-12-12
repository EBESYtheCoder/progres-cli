package config

import "path/filepath"

// Session is the saved login token. The password is never stored.
type Session struct {
	Token string `json:"token"`
}

// SessionPath returns the path of session.json.
func SessionPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "session.json"), nil
}

// LoadSession reads the saved session. A missing file returns os.ErrNotExist.
func LoadSession() (Session, error) {
	path, err := SessionPath()
	if err != nil {
		return Session{}, err
	}
	var s Session
	if err := readJSON(path, &s); err != nil {
		return Session{}, err
	}
	return s, nil
}

// SaveSession writes the session token with owner-only permissions.
func SaveSession(s Session) error {
	path, err := SessionPath()
	if err != nil {
		return err
	}
	return writeJSON(path, s)
}

// ClearSession deletes the saved session, ignoring a missing file.
func ClearSession() error {
	path, err := SessionPath()
	if err != nil {
		return err
	}
	return removeFile(path)
}
