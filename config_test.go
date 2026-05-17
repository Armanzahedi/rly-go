package main

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("UPSTREAM_HOST", "snp.armanzahedi.com")
	t.Setenv("UPSTREAM_PORT", "8443")
	t.Setenv("UPSTREAM_PATH", "/ws")
	t.Setenv("VLESS_UUID", "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	t.Setenv("LISTEN_PORT", "8080")

	cfg := Load()

	if cfg.UpstreamHost != "snp.armanzahedi.com" {
		t.Errorf("UpstreamHost = %q, want %q", cfg.UpstreamHost, "snp.armanzahedi.com")
	}
	if cfg.UpstreamPort != "8443" {
		t.Errorf("UpstreamPort = %q, want %q", cfg.UpstreamPort, "8443")
	}
	if cfg.UpstreamPath != "/ws" {
		t.Errorf("UpstreamPath = %q, want %q", cfg.UpstreamPath, "/ws")
	}
	if cfg.VlessUUID != "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee" {
		t.Errorf("VlessUUID = %q, want %q", cfg.VlessUUID, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	}
	if cfg.ListenPort != "8080" {
		t.Errorf("ListenPort = %q, want %q", cfg.ListenPort, "8080")
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("UPSTREAM_PORT", "")
	t.Setenv("UPSTREAM_PATH", "")
	t.Setenv("LISTEN_PORT", "")

	cfg := Load()

	if cfg.UpstreamPort != "8443" {
		t.Errorf("default UpstreamPort = %q, want %q", cfg.UpstreamPort, "8443")
	}
	if cfg.UpstreamPath != "/ws" {
		t.Errorf("default UpstreamPath = %q, want %q", cfg.UpstreamPath, "/ws")
	}
	if cfg.ListenPort != "8080" {
		t.Errorf("default ListenPort = %q, want %q", cfg.ListenPort, "8080")
	}
}

func TestCodespacesHost(t *testing.T) {
	t.Setenv("CODESPACE_NAME", "myrelay-abc123")
	t.Setenv("GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN", "app.github.dev")

	got := CodespacesHost("8080")
	want := "myrelay-abc123-8080.app.github.dev"
	if got != want {
		t.Errorf("CodespacesHost = %q, want %q", got, want)
	}
}

func TestCodespacesHostMissingVars(t *testing.T) {
	os.Unsetenv("CODESPACE_NAME")
	os.Unsetenv("GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN")

	got := CodespacesHost("8080")
	if got != "" {
		t.Errorf("CodespacesHost with missing vars = %q, want empty string", got)
	}
}
