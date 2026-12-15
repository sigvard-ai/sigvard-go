package sigvard

import "context"

// topicChanges is how a namespace's WaitFor follows its object live: set it as WaitSpec.Subscribe.
//
//	spec := WaitSpec[DatasetView]{
//		Read:      func(ctx context.Context) (DatasetView, error) { return s.Get(ctx, id) },
//		Subscribe: s.client.topicChanges(TopicDatasetDetail.Pattern, id),
//		...
//	}
//
// pattern is a catalogue pattern (a Topic variable's Pattern) and ids fill its placeholders in order, {org} left out
// to take the key's organization; a GUID may be given with or without dashes. The function it answers subscribes in
// the background on the topic's hub, through the client's one connection per hub, and answers at once with how to
// stop; it never answers an error. It calls changed (which must not block; WaitFor's does not) once the hub confirmed
// the subscription, on every frame, after every reconnect and when the subscription ends with an error, and the wait
// then reads the object itself. Where the topic cannot be followed, nothing calls changed and the wait reads at its
// longest interval. The subscription is left when stop is called or ctx ends.
//
// A stream that follows a topic (metrics, console lines) uses On instead: On(ctx, s.client.Events, TopicRunMetrics,
// []string{runID}, onFrame, &OnOptions{OnReconnect: readTheGap, OnError: fail, OnEnd: end}) answers once the
// subscription is confirmed, with how to leave it.
func (c *Client) topicChanges(pattern TopicPattern, ids ...string) func(ctx context.Context, changed func()) (stop func(), err error) {
	return c.Events.Changes(pattern, ids...)
}
