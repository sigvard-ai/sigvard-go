package sigvard

import "sync"

// EventsService holds live updates over the hubs: typed topics, one connection per hub opened on the first
// subscription, reconnect with a fresh token and every topic subscribed again, and the organization's events. Scope
// events:read and the topic's read scope.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EventsService struct {
	client *Client

	mu      sync.Mutex
	channel *liveChannel
	timings liveTimings
}

func newEventsService(c *Client) *EventsService {
	events := &EventsService{client: c}
	c.onClose(events.Close)
	return events
}
