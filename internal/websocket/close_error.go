package websocket

import "strconv"

// Close codes of RFC 6455, section 7.4.1, that this package sends or reads.
const (
	CloseNormal          = 1000
	CloseGoingAway       = 1001
	CloseProtocolError   = 1002
	CloseUnsupportedData = 1003
	CloseNoStatus        = 1005
	CloseAbnormal        = 1006
	CloseInvalidPayload  = 1007
	CloseMessageTooBig   = 1009
)

// CloseError is how a connection ended once a close frame was received: the peer's code and reason. A connection that
// broke without a close frame ends with the network error instead.
type CloseError struct {
	// Code is the peer's close code; CloseNoStatus when its frame had none.
	Code int
	// Reason is the peer's reason, possibly empty.
	Reason string
}

// Error answers the code and the reason.
func (e *CloseError) Error() string {
	text := "websocket: closed with code " + strconv.Itoa(e.Code)
	if e.Reason != "" {
		text += ": " + e.Reason
	}
	return text
}
