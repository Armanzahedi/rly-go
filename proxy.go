package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// upgrader accepts all origins — clients are Xray apps, not browsers.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func Handler(upstreamBase string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		upstreamURL := upstreamBase + r.URL.Path
		if r.URL.RawQuery != "" {
			upstreamURL += "?" + r.URL.RawQuery
		}

		upstream, _, err := websocket.DefaultDialer.Dial(upstreamURL, nil)
		if err != nil {
			log.Printf("upstream dial %s: %v", upstreamURL, err)
			http.Error(w, "bad gateway", http.StatusBadGateway)
			return
		}
		defer upstream.Close()

		client, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade: %v", err)
			return
		}
		defer client.Close()

		errc := make(chan error, 2)
		go copyFrames(upstream, client, errc)
		go copyFrames(client, upstream, errc)
		<-errc
		upstream.Close()
		client.Close()
		<-errc
	}
}

func copyFrames(dst, src *websocket.Conn, errc chan<- error) {
	for {
		mt, msg, err := src.ReadMessage()
		if err != nil {
			errc <- err
			return
		}
		if err := dst.WriteMessage(mt, msg); err != nil {
			errc <- err
			return
		}
	}
}
