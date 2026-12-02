// Package relay resolves endpoint URLs against the relay server's base address.
package relay

import (
	"fmt"
	"net/url"
	"strings"
)

// EndpointPaths served by the relay server.
const (
	EstablishSender   = "/establish-sender"
	EstablishReceiver = "/establish-receiver"
	Version           = "/version"
)

// WebSocketURL resolves path against base and returns an absolute ws(s) URL.
// base may use the http(s) or ws(s) scheme; the port and any path prefix
// (e.g. a reverse proxy mount point) are preserved.
func WebSocketURL(base, path string) (string, error) {
	u, err := resolve(base, path)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	}
	return u.String(), nil
}

// HTTPURL resolves path against base and returns an absolute http(s) URL.
func HTTPURL(base, path string) (string, error) {
	u, err := resolve(base, path)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "ws":
		u.Scheme = "http"
	case "wss":
		u.Scheme = "https"
	}
	return u.String(), nil
}

func resolve(base, path string) (*url.URL, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("parsing relay address %q: %w", base, err)
	}
	switch u.Scheme {
	case "http", "https", "ws", "wss":
	default:
		return nil, fmt.Errorf("relay address %q must use an http(s) or ws(s) scheme", base)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("relay address %q is missing a host", base)
	}
	u.Path = strings.TrimSuffix(u.Path, "/") + path
	u.RawQuery = ""
	u.Fragment = ""
	return u, nil
}
