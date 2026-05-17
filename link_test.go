package main

import (
	"strings"
	"testing"
)

func TestVLESSLink(t *testing.T) {
	got := VLESSLink(
		"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
		"myrelay-abc123-8080.app.github.dev",
		"/ws",
		"MyRelay",
	)

	checks := []struct {
		contains string
		label    string
	}{
		{"vless://aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee@", "uuid prefix"},
		{"myrelay-abc123-8080.app.github.dev:443", "host:port"},
		{"type=ws", "type param"},
		{"security=tls", "security param"},
		{"sni=myrelay-abc123-8080.app.github.dev", "sni param"},
		{"#", "label separator"},
	}

	for _, c := range checks {
		if !strings.Contains(got, c.contains) {
			t.Errorf("link missing %s: %q not found in %q", c.label, c.contains, got)
		}
	}
}
