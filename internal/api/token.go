package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Token holds the claims read from a PROGRES JWT.
type Token struct {
	Raw       string
	UUID      string
	ExpiresAt time.Time
}

// ParseToken decodes the payload of a PROGRES JWT without checking its
// signature (the server checks it). Only the UUID and expiry are needed.
func ParseToken(raw string) (Token, error) {
	raw = strings.TrimSpace(raw)
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Token{}, errors.New("invalid token: expected 3 parts")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		payload, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return Token{}, fmt.Errorf("invalid token payload: %w", err)
		}
	}
	var claims struct {
		UUID string `json:"uuid"`
		Exp  int64  `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Token{}, fmt.Errorf("invalid token claims: %w", err)
	}
	if claims.UUID == "" {
		return Token{}, errors.New("token has no student id")
	}
	return Token{
		Raw:       raw,
		UUID:      claims.UUID,
		ExpiresAt: time.Unix(claims.Exp, 0),
	}, nil
}

// Valid reports whether the token has a UUID and has not expired at now.
func (t Token) Valid(now time.Time) bool {
	return t.UUID != "" && !t.ExpiresAt.IsZero() && now.Before(t.ExpiresAt)
}
