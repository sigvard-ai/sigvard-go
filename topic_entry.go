package sigvard

import "reflect"

// TopicEntry is what the catalogue knows of one topic: the hub that carries it, the key's scopes it takes, the read its
// payload mirrors and the payload's Go type.
type TopicEntry struct {
	// Pattern is the topic's pattern.
	Pattern TopicPattern
	// Hub is the hub to subscribe on.
	Hub LiveHub
	// Scopes are the scopes the key needs, all of them; empty where any key may follow it.
	Scopes []string
	// Read is the read (an operationId) whose data the payload is, where there is one.
	Read string
	// Stream says that a frame is one line or point of a stream rather than the whole state.
	Stream bool
	// OrganizationFeed says that the organization's events (Events.Organization) forward the topic's frames.
	OrganizationFeed bool
	// Payload is the Go type a frame decodes into; json.RawMessage where no published schema describes it yet.
	Payload reflect.Type
}
