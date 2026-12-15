// Package websocket is the small RFC 6455 WebSocket client the live channel uses, built on the standard library
// only. It speaks the client side: the opening handshake over a TCP or TLS connection, masked frames, text, binary,
// close, ping and pong frames, fragmented messages and the close handshake. It has no extensions and no subprotocols.
package websocket

// MessageType is the kind of a whole message: text (UTF-8) or binary.
type MessageType int

const (
	// TextMessage is a message of UTF-8 text.
	TextMessage MessageType = 1
	// BinaryMessage is a message of bytes.
	BinaryMessage MessageType = 2
)
