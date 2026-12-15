package sigvard

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
)

// Organization follows the whole organization at once: org:{org}:events on the runs hub and on the inference hub, two
// connections for every run's status, metrics, findings and exports, the sweeps, flows and notices, and every
// endpoint with its pulse. Each frame names its topic and pattern, its payload decoded into the pattern's type
// (OrganizationEvent). It needs events:read besides each hub's read scope; a hub the key may not read is left out,
// and it fails only when neither may be read. The stream ends as Subscribe's do.
func (e *EventsService) Organization(ctx context.Context) (*Stream[OrganizationEvent], error) {
	if ctx.Err() != nil {
		return nil, contextError(ctx, "", "Following the organization's events")
	}
	queue := newLiveQueue[OrganizationEvent]()
	follow := func(hub LiveHub, pattern TopicPattern) (func() error, error) {
		wire, err := e.topic(ctx, pattern, nil)
		if err != nil {
			return nil, err
		}
		return e.live().hub(hub).subscribe(ctx, wire, &hubListener{
			all:   true,
			fail:  queue.fail,
			ended: func() { queue.fail(errLiveEnded) },
			frame: func(raw json.RawMessage, topic string) {
				pattern, ok := patternOf(topic, hub)
				if !ok || !liveTopics[pattern].OrganizationFeed {
					return
				}
				payload, err := decodePayload(liveTopics[pattern].Payload, raw)
				if err != nil {
					e.warn("a live frame did not decode", "topic", topic, "error", err.Error())
					return
				}
				queue.push(OrganizationEvent{Pattern: pattern, Topic: topic, Payload: payload, Raw: raw})
			},
		})
	}
	feeds := []struct {
		hub     LiveHub
		pattern TopicPattern
	}{{HubRuns, TopicOrgEvents.Pattern}, {HubInference, TopicOrgEventsInference.Pattern}}
	leaves := make([]func() error, len(feeds))
	failures := make([]error, len(feeds))
	var wait sync.WaitGroup
	for i, feed := range feeds {
		wait.Add(1)
		go func() {
			defer wait.Done()
			leaves[i], failures[i] = follow(feed.hub, feed.pattern)
		}()
	}
	wait.Wait()

	var held []func() error
	var fatal, refused error
	for i, failure := range failures {
		var denied *PermissionDeniedError
		switch {
		case failure == nil:
			held = append(held, leaves[i])
		case errors.As(failure, &denied):
			if refused == nil {
				refused = failure
			}
			e.warn("organization events: a hub refused", "hub", string(feeds[i].hub), "error", failure.Error())
		case fatal == nil:
			fatal = failure
		}
	}
	leave := func() error {
		for _, leaveOne := range held {
			_ = leaveOne()
		}
		return nil
	}
	if fatal != nil || len(held) == 0 {
		_ = leave()
		if fatal != nil {
			return nil, fatal
		}
		return nil, refused
	}
	return liveStream(ctx, queue, leave), nil
}
