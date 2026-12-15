package websocket

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// acceptGUID is the fixed GUID of RFC 6455, section 1.3, that the server's Sec-WebSocket-Accept is made with.
const acceptGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// AcceptKey answers the Sec-WebSocket-Accept value of a Sec-WebSocket-Key.
func AcceptKey(key string) string {
	sum := sha1.Sum([]byte(key + acceptGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// Dial opens a WebSocket connection to rawURL (ws://, wss://, or http:// and https:// taken as them): the TCP
// connection, TLS for wss, and the opening handshake. ctx bounds the dial and the handshake only.
func Dial(ctx context.Context, rawURL string, opts *DialOptions) (*Conn, error) {
	if opts == nil {
		opts = &DialOptions{}
	}
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, &HandshakeError{Reason: "the address is not a URL"}
	}
	secure := false
	switch strings.ToLower(target.Scheme) {
	case "ws", "http":
		target.Scheme = "http"
	case "wss", "https":
		target.Scheme = "https"
		secure = true
	default:
		return nil, &HandshakeError{Reason: "the address is not ws:// or wss://"}
	}
	address := target.Host
	if target.Port() == "" {
		if secure {
			address = net.JoinHostPort(target.Hostname(), "443")
		} else {
			address = net.JoinHostPort(target.Hostname(), "80")
		}
	}
	dial := opts.NetDialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	netConn, err := dial(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	// The handshake is bounded by ctx: its end breaks the reads and writes.
	stop := context.AfterFunc(ctx, func() { _ = netConn.SetDeadline(time.Unix(1, 0)) })
	conn, err := handshake(ctx, netConn, target, secure, opts)
	stopped := stop()
	if err == nil && !stopped {
		err = ctx.Err()
	}
	if err != nil {
		_ = netConn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	_ = conn.netConn.SetDeadline(time.Time{})
	return conn, nil
}

func handshake(ctx context.Context, netConn net.Conn, target *url.URL, secure bool, opts *DialOptions) (*Conn, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = netConn.SetDeadline(deadline)
	}
	if secure {
		config := &tls.Config{}
		if opts.TLSConfig != nil {
			config = opts.TLSConfig.Clone()
		}
		if config.ServerName == "" {
			config.ServerName = target.Hostname()
		}
		config.NextProtos = []string{"http/1.1"}
		tlsConn := tls.Client(netConn, config)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return nil, err
		}
		netConn = tlsConn
	}
	var nonce [16]byte
	_, _ = rand.Read(nonce[:])
	key := base64.StdEncoding.EncodeToString(nonce[:])
	request := &http.Request{
		Method:     http.MethodGet,
		URL:        target,
		Host:       target.Host,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{},
	}
	for name, values := range opts.Header {
		request.Header[http.CanonicalHeaderKey(name)] = append([]string(nil), values...)
	}
	request.Header.Set("Upgrade", "websocket")
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Sec-WebSocket-Key", key)
	request.Header.Set("Sec-WebSocket-Version", "13")
	writer := bufio.NewWriter(netConn)
	if err := request.Write(writer); err != nil {
		return nil, err
	}
	if err := writer.Flush(); err != nil {
		return nil, err
	}
	reader := bufio.NewReaderSize(netConn, 4096)
	response, err := http.ReadResponse(reader, request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusSwitchingProtocols {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		_ = response.Body.Close()
		return nil, &HandshakeError{Status: response.StatusCode, Reason: "the server did not switch protocols"}
	}
	switch {
	case !strings.EqualFold(response.Header.Get("Upgrade"), "websocket"):
		return nil, &HandshakeError{Status: response.StatusCode, Reason: "the answer lacks Upgrade: websocket"}
	case !headerHasToken(response.Header, "Connection", "upgrade"):
		return nil, &HandshakeError{Status: response.StatusCode, Reason: "the answer lacks Connection: Upgrade"}
	case response.Header.Get("Sec-WebSocket-Accept") != AcceptKey(key):
		return nil, &HandshakeError{Status: response.StatusCode, Reason: "the answer's Sec-WebSocket-Accept is wrong"}
	case response.Header.Get("Sec-WebSocket-Extensions") != "":
		return nil, &HandshakeError{Status: response.StatusCode, Reason: "the server chose an extension that was not offered"}
	}
	return newConn(netConn, reader, true, opts), nil
}

// headerHasToken reports whether a comma-separated header holds token, case aside.
func headerHasToken(header http.Header, name, token string) bool {
	for _, value := range header.Values(name) {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}
