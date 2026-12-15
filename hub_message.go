package sigvard

import "encoding/json"

// hubMessage is a message of the SignalR JSON hub protocol the live channel uses: an invocation (1), a completion (3),
// a ping (6) and a close (7). Stream messages (2, 4, 5) are not used by the hubs and are ignored. The handshake's
// answer is a message without a type.
type hubMessage struct {
	Type           int               `json:"type,omitempty"`
	InvocationID   string            `json:"invocationId,omitempty"`
	Target         string            `json:"target,omitempty"`
	Arguments      []json.RawMessage `json:"arguments,omitempty"`
	Result         json.RawMessage   `json:"result,omitempty"`
	Error          string            `json:"error,omitempty"`
	AllowReconnect bool              `json:"allowReconnect,omitempty"`
}
