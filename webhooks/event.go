package webhooks

import "encoding/json"

// Event is a verified webhook event, told apart by Type. The part its type speaks of is set and the others are nil:
// Run for a run's event, Flow for a flow's, Billing for a money event, Endpoint for endpoint.ready; webhook.test
// carries none.
//
//	switch {
//	case event.Type == webhooks.EventRunCheckpointSaved:
//		fmt.Println(event.Run.Checkpoint.Name)
//	case event.Type == webhooks.EventEndpointReady:
//		fmt.Println(event.Endpoint.Link)
//	}
//
// A type added after this SDK version still verifies and is answered as it came, its body in Raw; handle a type you
// do not know by ignoring it.
type Event struct {
	// ID is the event's id: the same in every post of one event, to every webhook, on every try. A repeat is an ID
	// already seen.
	ID string `json:"id"`
	// Type is the event's type.
	Type EventType `json:"type"`
	// CreatedAt is when the event happened (ISO 8601).
	CreatedAt string `json:"createdAt"`
	// OrganizationID is the organization the event belongs to.
	OrganizationID string `json:"organizationId"`
	// Run is the run a run's event tells of; nil for any other.
	Run *Run `json:"run"`
	// Flow is the flow a flow's event tells of; nil for any other.
	Flow *Flow `json:"flow"`
	// Billing is what a money event tells; nil for any other.
	Billing *Billing `json:"billing"`
	// Endpoint is the endpoint an endpoint.ready event tells of; nil for any other.
	Endpoint *Endpoint `json:"endpoint"`
	// Raw is the body exactly as it was signed.
	Raw json.RawMessage `json:"-"`
}
