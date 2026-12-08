// Package i18n holds the interface messages in English and French.
//
// English phrases are the message keys. When the current language is French,
// T looks the phrase up in fr.go and falls back to English when missing.
package i18n

import (
	"fmt"
	"strings"
	"sync"
)

// Lang is an interface language.
type Lang string

const (
	EN Lang = "en"
	FR Lang = "fr"
)

var (
	mu      sync.RWMutex
	current = EN
)

// Set changes the language used by T.
func Set(l Lang) {
	mu.Lock()
	current = l
	mu.Unlock()
}

// Current returns the language used by T.
func Current() Lang {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

// Parse reads a language code such as "en" or "fr".
func Parse(s string) (Lang, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "en", "english":
		return EN, true
	case "fr", "french", "francais", "français":
		return FR, true
	}
	return EN, false
}

// T returns the translation of key in the current language.
func T(key string) string {
	if Current() == FR {
		if translated, ok := fr[key]; ok && translated != "" {
			return translated
		}
	}
	return key
}

// Tf formats the translation of key with args.
func Tf(key string, args ...any) string {
	format := T(key)
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
