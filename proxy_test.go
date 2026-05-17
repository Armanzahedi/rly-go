package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestProxyHandlerEcho(t *testing.T) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	// fake upstream: echo server
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			mt, msg, err := conn.ReadMessage()
			if err != nil {
				break
			}
			conn.WriteMessage(mt, msg)
		}
	}))
	defer upstream.Close()

	upstreamBase := "ws" + strings.TrimPrefix(upstream.URL, "http")

	relay := httptest.NewServer(Handler(upstreamBase))
	defer relay.Close()

	relayURL := "ws" + strings.TrimPrefix(relay.URL, "http") + "/ws"
	client, _, err := websocket.DefaultDialer.Dial(relayURL, nil)
	if err != nil {
		t.Fatalf("dial relay: %v", err)
	}
	defer client.Close()

	want := "hello relay"
	if err := client.WriteMessage(websocket.TextMessage, []byte(want)); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, got, err := client.ReadMessage()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestProxyHandlerUpstreamDown(t *testing.T) {
	relay := httptest.NewServer(Handler("ws://127.0.0.1:1"))
	defer relay.Close()

	relayURL := "ws" + strings.TrimPrefix(relay.URL, "http") + "/ws"
	_, resp, err := websocket.DefaultDialer.Dial(relayURL, nil)
	if err == nil {
		t.Fatal("expected dial to fail when upstream is down")
	}
	if resp != nil && resp.StatusCode != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", resp.StatusCode)
	}
}
