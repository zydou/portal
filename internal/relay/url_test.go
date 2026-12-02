package relay_test

import (
	"testing"

	"github.com/zydou/portal/internal/relay"
	"github.com/stretchr/testify/assert"
)

func TestWebSocketURL(t *testing.T) {
	tests := []struct {
		name    string
		base    string
		path    string
		want    string
		wantErr bool
	}{
		{name: "http", base: "http://127.0.0.1:8080", path: relay.EstablishSender, want: "ws://127.0.0.1:8080/establish-sender"},
		{name: "https", base: "https://relay.example.com", path: relay.EstablishReceiver, want: "wss://relay.example.com/establish-receiver"},
		{name: "ws", base: "ws://relay.example.com:1234", path: relay.EstablishSender, want: "ws://relay.example.com:1234/establish-sender"},
		{name: "wss", base: "wss://relay.example.com", path: relay.EstablishReceiver, want: "wss://relay.example.com/establish-receiver"},
		{name: "path prefix", base: "https://relay.example.com/portal", path: relay.EstablishSender, want: "wss://relay.example.com/portal/establish-sender"},
		{name: "trailing slash", base: "https://relay.example.com/portal/", path: relay.EstablishSender, want: "wss://relay.example.com/portal/establish-sender"},
		{name: "ipv6", base: "http://[::1]:8080", path: relay.EstablishSender, want: "ws://[::1]:8080/establish-sender"},
		{name: "missing scheme", base: "relay.example.com", path: relay.EstablishSender, wantErr: true},
		{name: "missing host", base: "https://", path: relay.EstablishSender, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := relay.WebSocketURL(tt.base, tt.path)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHTTPURL(t *testing.T) {
	tests := []struct {
		name string
		base string
		path string
		want string
	}{
		{name: "http", base: "http://127.0.0.1:8080", path: relay.Version, want: "http://127.0.0.1:8080/version"},
		{name: "https", base: "https://relay.example.com", path: relay.Version, want: "https://relay.example.com/version"},
		{name: "ws", base: "ws://relay.example.com", path: relay.Version, want: "http://relay.example.com/version"},
		{name: "wss", base: "wss://relay.example.com", path: relay.Version, want: "https://relay.example.com/version"},
		{name: "path prefix", base: "https://relay.example.com/portal", path: relay.Version, want: "https://relay.example.com/portal/version"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := relay.HTTPURL(tt.base, tt.path)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
