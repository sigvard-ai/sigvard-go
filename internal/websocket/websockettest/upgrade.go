// Package websockettest serves the server side of a WebSocket for tests: the fake hubs of the live channel's tests
// upgrade their requests with it.
package websockettest

import (
	"errors"
	"net/http"
	"strings"

	"github.com/sigvard-ai/sigvard-go/internal/websocket"
)

// Upgrade answers a WebSocket opening handshake with 101 and answers the server side of the connection. It answers 400
// and an error when the request is not a version 13 upgrade.
func Upgrade(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if r.Method != http.MethodGet || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || key == "" ||
		r.Header.Get("Sec-WebSocket-Version") != "13" {
		http.Error(w, "not a WebSocket upgrade", http.StatusBadRequest)
		return nil, errors.New("websockettest: not a WebSocket upgrade")
	}
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "cannot hijack", http.StatusInternalServerError)
		return nil, errors.New("websockettest: the response cannot be hijacked")
	}
	netConn, buffered, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}
	answer := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " +
		websocket.AcceptKey(key) + "\r\n\r\n"
	if _, err := buffered.WriteString(answer); err != nil {
		_ = netConn.Close()
		return nil, err
	}
	if err := buffered.Flush(); err != nil {
		_ = netConn.Close()
		return nil, err
	}
	return websocket.ServerConn(netConn, buffered.Reader), nil
}
