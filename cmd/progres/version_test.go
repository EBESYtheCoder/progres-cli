package main

import (
	"runtime/debug"
	"testing"
)

func TestModuleVersion(t *testing.T) {
	cases := map[string]string{
		"":         "dev",
		"(devel)":  "dev",
		"v1.2.3":   "v1.2.3",
		"v0.1.0-1": "v0.1.0-1",
	}
	for input, want := range cases {
		if got := moduleVersion(input); got != want {
			t.Errorf("moduleVersion(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuildVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "v9.9.9"
	if got := buildVersion(); got != "v9.9.9" {
		t.Errorf("injected version = %q, want v9.9.9", got)
	}

	version = "dev"
	want := "dev"
	if info, ok := debug.ReadBuildInfo(); ok {
		want = moduleVersion(info.Main.Version)
	}
	if got := buildVersion(); got != want {
		t.Errorf("fallback version = %q, want %q", got, want)
	}
}
