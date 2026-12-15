package sigvard

import "encoding/json"

// hubListener is who receives a topic's frames on a hub connection. Its functions are called on the connection's
// reader goroutine: they must not block.
type hubListener struct {
	// frame gets a frame of the topic: its payload and the wire topic it came on.
	frame func(payload json.RawMessage, topic string)
	// fail hears that the subscription ended with an error: refused, or the channel failed for good. Optional.
	fail func(err error)
	// ended hears that the client closed its live connections: no more frames come. Optional.
	ended func()
	// reconnected hears that the connection came back and the topic was subscribed again; frames sent while it was down
	// were lost. Optional.
	reconnected func()
	// all receives every frame of the connection, not only its own topic's (the organization's events).
	all bool
}
