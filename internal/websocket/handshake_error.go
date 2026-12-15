package websocket

import "strconv"

// HandshakeError says that the server did not switch to the WebSocket protocol: it answered Status (0 when the answer
// was not a valid upgrade at all) and Reason says what was wrong.
type HandshakeError struct {
	// Status is the HTTP status the server answered.
	Status int
	// Reason says what was wrong with the answer.
	Reason string
}

// Error answers the status and the reason.
func (e *HandshakeError) Error() string {
	text := "websocket: the handshake failed"
	if e.Status != 0 {
		text += " (HTTP " + strconv.Itoa(e.Status) + ")"
	}
	if e.Reason != "" {
		text += ": " + e.Reason
	}
	return text
}
