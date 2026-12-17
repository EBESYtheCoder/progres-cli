package api

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func makeToken(t *testing.T, claims any) string {
	t.Helper()
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc(payload) + ".sig"
}

func TestParseToken(t *testing.T) {
	const uuid = "00000000-0000-4000-8000-000000000001"
	exp := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	raw := makeToken(t, map[string]any{"uuid": uuid, "exp": exp.Unix()})

	tok, err := ParseToken(raw)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if tok.UUID != uuid {
		t.Errorf("UUID = %q, want %q", tok.UUID, uuid)
	}
	if !tok.ExpiresAt.Equal(exp) {
		t.Errorf("ExpiresAt = %v, want %v", tok.ExpiresAt, exp)
	}
	if tok.Raw != raw {
		t.Error("Raw token not preserved")
	}
	if !tok.Valid(exp.Add(-time.Minute)) {
		t.Error("token should be valid before expiry")
	}
	if tok.Valid(exp) {
		t.Error("token should be invalid at expiry")
	}
}

func TestParsePaddedPayload(t *testing.T) {
	// Standard URL encoding adds padding; JWT normally omits it but accept both.
	enc := base64.URLEncoding.EncodeToString
	payload := enc([]byte(`{"uuid":"abc","exp":4102444800}`))
	raw := "aGVhZGVy." + payload + ".sig"
	tok, err := ParseToken(raw)
	if err != nil {
		t.Fatalf("ParseToken padded: %v", err)
	}
	if tok.UUID != "abc" {
		t.Errorf("UUID = %q, want abc", tok.UUID)
	}
}

func TestParseTokenErrors(t *testing.T) {
	cases := map[string]string{
		"two parts":       "a.b",
		"bad base64":      "a.!!!.c",
		"bad json":        "a." + base64.RawURLEncoding.EncodeToString([]byte("not json")) + ".c",
		"missing uuid":    makeToken(t, map[string]any{"exp": 4102444800}),
		"empty token":     "",
		"whitespace only": "   ",
	}
	for name, raw := range cases {
		if _, err := ParseToken(raw); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestTokenValidZero(t *testing.T) {
	if (Token{}).Valid(time.Now()) {
		t.Error("zero token should not be valid")
	}
	if (Token{UUID: "x"}).Valid(time.Now()) {
		t.Error("token without expiry should not be valid")
	}
}
