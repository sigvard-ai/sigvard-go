package sigvard

// heldTopic is a topic a hub connection holds: its listeners and whether the hub confirmed it. Its fields are guarded
// by the connection's mutex; confirm closes once the subscription is settled, err then saying how.
type heldTopic struct {
	listeners map[*hubListener]struct{}
	confirmed bool
	settled   bool
	confirm   chan struct{}
	err       error
}

func newHeldTopic() *heldTopic {
	return &heldTopic{listeners: map[*hubListener]struct{}{}, confirm: make(chan struct{})}
}

// settle settles the subscription once: confirmed when err is nil, refused otherwise.
func (t *heldTopic) settle(err error) {
	if t.settled {
		return
	}
	t.settled = true
	t.err = err
	close(t.confirm)
}
