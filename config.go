package main

import (
	"fmt"
	"os"
)

type Config struct {
	UpstreamHost string
	UpstreamPort string
	UpstreamPath string
	VlessUUID    string
	ListenPort   string
}

func Load() Config {
	return Config{
		UpstreamHost: getenv("UPSTREAM_HOST", ""),
		UpstreamPort: getenv("UPSTREAM_PORT", "8443"),
		UpstreamPath: getenv("UPSTREAM_PATH", "/ws"),
		VlessUUID:    getenv("VLESS_UUID", ""),
		ListenPort:   getenv("LISTEN_PORT", "8080"),
	}
}

func CodespacesHost(port string) string {
	name := os.Getenv("CODESPACE_NAME")
	domain := os.Getenv("GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN")
	if name == "" || domain == "" {
		return ""
	}
	return fmt.Sprintf("%s-%s.%s", name, port, domain)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
