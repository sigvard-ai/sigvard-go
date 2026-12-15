package sigvard

// OnOptions are the callbacks of a live subscription besides its frames (Events.On, On). They are called on the
// connection's reader goroutine: they must not block.
type OnOptions struct {
	// OnError hears a final error after the subscription was confirmed: the topic refused after a reconnect, the
	// organization's connection limit, a key that no longer works. No frame follows.
	OnError func(err error)
	// OnReconnect hears that the connection came back and the topic was subscribed again: frames sent while it was
	// down were lost, so read what a stream missed. A topic that sends its state at once sends it again.
	OnReconnect func()
	// OnEnd hears that the client closed its live connections (Close): no frame follows.
	OnEnd func()
}
