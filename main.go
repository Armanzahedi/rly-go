package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg := Load()

	if cfg.UpstreamHost == "" || cfg.VlessUUID == "" {
		log.Fatal("UPSTREAM_HOST and VLESS_UUID env vars must be set")
	}

	upstreamBase := fmt.Sprintf("wss://%s:%s", cfg.UpstreamHost, cfg.UpstreamPort)

	host := CodespacesHost(cfg.ListenPort)
	if host != "" {
		link := VLESSLink(cfg.VlessUUID, host, cfg.UpstreamPath, "rly-go")
		fmt.Println("=== V2RayN share link ===")
		fmt.Println(link)
		fmt.Println("=========================")
	} else {
		fmt.Println("(not running in Codespaces — share link unavailable)")
		fmt.Printf("upstream: %s%s\n", upstreamBase, cfg.UpstreamPath)
	}

	http.HandleFunc("/", Handler(upstreamBase))
	addr := ":" + cfg.ListenPort
	log.Printf("relay listening on %s → %s", addr, upstreamBase)
	log.Fatal(http.ListenAndServe(addr, nil))
}
