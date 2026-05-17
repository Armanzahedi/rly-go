package main

import (
	"fmt"
	"net/url"
)

func VLESSLink(uuid, host, path, label string) string {
	params := url.Values{}
	params.Set("type", "ws")
	params.Set("path", path)
	params.Set("security", "tls")
	params.Set("sni", host)
	return fmt.Sprintf("vless://%s@%s:443?%s#%s",
		uuid, host, params.Encode(), url.PathEscape(label))
}
