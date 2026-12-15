package websocket

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"time"
)

// DialOptions are the settings of Dial; the zero value is usable.
type DialOptions struct {
	// Header holds the headers sent with the opening handshake.
	Header http.Header
	// TLSConfig is the TLS configuration of a wss:// address. Default the system's roots and the host's name.
	TLSConfig *tls.Config
	// NetDialContext opens the TCP connection. Default a net.Dialer.
	NetDialContext func(ctx context.Context, network, address string) (net.Conn, error)
	// MaxMessageSize is the largest message, fragments joined, that is read; a larger one closes the connection with
	// code 1009. Default 32 MiB.
	MaxMessageSize int64
	// WriteTimeout bounds each write. Default 10 seconds.
	WriteTimeout time.Duration
	// CloseTimeout is how long Close waits for the peer's close frame. Default 2 seconds.
	CloseTimeout time.Duration
}
