package sigvard

import "time"

// liveTimings are the timings of the live connections; tests shorten them.
type liveTimings struct {
	// backoffFirst and backoffMax bound the waits between reconnects: from the first, doubling, up to the most.
	backoffFirst time.Duration
	backoffMax   time.Duration
	// keepAlive is how often the client pings the hub.
	keepAlive time.Duration
	// serverTimeout is how long the hub may stay silent before the connection is taken as lost.
	serverTimeout time.Duration
	// connectTimeout bounds the negotiate call, the socket's opening, the handshake and an unsubscribe.
	connectTimeout time.Duration
}

// withDefaults answers the timings with every unset one at its default: 1 s to 30 s, 15 s, 30 s and 30 s.
func (t liveTimings) withDefaults() liveTimings {
	if t.backoffFirst <= 0 {
		t.backoffFirst = time.Second
	}
	if t.backoffMax <= 0 {
		t.backoffMax = 30 * time.Second
	}
	if t.keepAlive <= 0 {
		t.keepAlive = 15 * time.Second
	}
	if t.serverTimeout <= 0 {
		t.serverTimeout = 30 * time.Second
	}
	if t.connectTimeout <= 0 {
		t.connectTimeout = 30 * time.Second
	}
	return t
}
