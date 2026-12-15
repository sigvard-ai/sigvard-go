package sigvard

import (
	"context"
	"encoding/json"

	"reflect"
	"strings"
)

// Subscribe follows a topic and answers its frames typed by the topic's payload, once the hub confirmed
// the subscription. Each {name} of the pattern takes one id in order; {org} is the key's organization when left out.
// It needs the topic's scopes (TopicEntry.Scopes).
//
//	statuses, err := sigvard.Subscribe(ctx, client.Events, sigvard.TopicRunStatus, runID)
//	if err != nil {
//		return err
//	}
//	defer statuses.Close()
//	for statuses.Next() {
//		fmt.Println(statuses.Current().Status)
//	}
//
// The stream ends with Close, with ctx, with the client's Close (no error), or with a final error of the channel (a
// refused topic, the organization's connection limit, a key that no longer works). Frames sent while a connection was
// down are lost: a topic that sends its state at once sends it again after the reconnect; On with OnReconnect says
// when to read the gap. A frame that does not decode into T is logged and skipped. Subscribe is a function, not a
// method, because Go methods cannot take type parameters.
func Subscribe[T any](ctx context.Context, events *EventsService, topic Topic[T], ids ...string) (*Stream[T], error) {
	queue := newLiveQueue[T]()
	leave, err := On(ctx, events, topic, ids, func(payload T, _ string) { queue.push(payload) },
		&OnOptions{OnError: queue.fail, OnEnd: func() { queue.fail(errLiveEnded) }})
	if err != nil {
		return nil, err
	}
	return liveStream(ctx, queue, leave), nil
}

// On is the callback form of Subscribe: onFrame gets every frame of the topic, decoded into T, with the wire topic it
// came on. It answers once the hub confirmed the subscription, with how to leave it; opts may be nil. The callbacks
// run on the connection's reader goroutine and must not block.
func On[T any](ctx context.Context, events *EventsService, topic Topic[T], ids []string, onFrame func(payload T, topic string), opts *OnOptions) (func() error, error) {
	return events.On(ctx, topic.Pattern, ids, func(raw json.RawMessage, wire string) {
		var payload T
		if err := decodeFrame(raw, &payload); err != nil {
			events.warn("a live frame did not decode", "topic", wire, "error", err.Error())
			return
		}
		onFrame(payload, wire)
	}, opts)
}

// SubscribeRaw follows a topic of the catalogue and answers its frames undecoded; Subscribe answers them typed.
func (e *EventsService) SubscribeRaw(ctx context.Context, pattern TopicPattern, ids ...string) (*Stream[json.RawMessage], error) {
	queue := newLiveQueue[json.RawMessage]()
	leave, err := e.On(ctx, pattern, ids, func(payload json.RawMessage, _ string) { queue.push(payload) },
		&OnOptions{OnError: queue.fail, OnEnd: func() { queue.fail(errLiveEnded) }})
	if err != nil {
		return nil, err
	}
	return liveStream(ctx, queue, leave), nil
}

// On follows a topic of the catalogue with callbacks: onFrame gets every frame undecoded, with the wire topic it came
// on. It answers once the hub confirmed the subscription, with how to leave it (leaving waits for the hub's answer, at
// most 30 seconds); opts may be nil. It answers an *InvalidRequestError for a pattern the catalogue lacks or a wrong
// number of ids, a *PermissionDeniedError when the hub refuses the topic, an *AuthenticationError when no access token
// can be had, a *LiveConnectionLimitError when the organization's live connections are all taken, and the context's
// error when ctx ends before the hub confirmed. ctx bounds the subscribing only: the subscription lasts until left.
func (e *EventsService) On(ctx context.Context, pattern TopicPattern, ids []string, onFrame func(payload json.RawMessage, topic string), opts *OnOptions) (func() error, error) {
	if ctx.Err() != nil {
		return nil, contextError(ctx, "", "Subscribing to "+string(pattern))
	}
	entry, ok := liveTopics[pattern]
	if !ok {
		return nil, invalid("No published topic " + string(pattern) + ".")
	}
	wire, err := e.topic(ctx, pattern, ids)
	if err != nil {
		return nil, err
	}
	if opts == nil {
		opts = &OnOptions{}
	}
	return e.live().hub(entry.Hub).subscribe(ctx, wire, &hubListener{
		frame:       onFrame,
		fail:        opts.OnError,
		reconnected: opts.OnReconnect,
		ended:       opts.OnEnd,
	})
}

// Close closes every live connection of the client: each stream ends without an error and each OnEnd is called. A
// later subscription opens the connections again. Client.Close calls it.
func (e *EventsService) Close() error {
	e.mu.Lock()
	channel := e.channel
	e.channel = nil
	e.mu.Unlock()
	if channel != nil {
		channel.close()
	}
	return nil
}

// topic answers the wire topic of a pattern, the key's organization filling {org} when the ids leave it out.
func (e *EventsService) topic(ctx context.Context, pattern TopicPattern, ids []string) (string, error) {
	organizationID := ""
	if strings.Contains(string(pattern), "{org}") {
		organizationID = e.client.OrganizationID()
		if organizationID == "" {
			claims, err := e.client.WhoAmI(ctx)
			if err != nil {
				return "", err
			}
			organizationID = claims.OrganizationID
		}
	}
	return topicFor(pattern, ids, organizationID)
}

// live answers the client's live channel, made on first use from the client's settings and session.
func (e *EventsService) live() *liveChannel {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.channel == nil {
		c := e.client
		e.channel = &liveChannel{
			baseURL: c.config.baseURL,
			hubURLs: c.config.hubURLs,
			settings: hubConnectionConfig{
				token:      c.session.token,
				invalidate: c.session.invalidate,
				httpClient: c.transport.config.httpClient,
				headers:    c.transport.config.headers,
				logger:     c.config.logger,
				timings:    e.timings,
			},
		}
	}
	return e.channel
}

func (e *EventsService) warn(message string, args ...any) {
	if logger := e.client.config.logger; logger != nil {
		logger.Warn(message, args...)
	}
}

func (e *EventsService) debug(message string, args ...any) {
	if logger := e.client.config.logger; logger != nil {
		logger.Debug(message, args...)
	}
}

// liveStream answers a stream over a subscription's queue: it leaves the subscription when closed or when ctx ends.
func liveStream[T any](ctx context.Context, queue *liveQueue[T], leave func() error) *Stream[T] {
	stopWatching := context.AfterFunc(ctx, func() { _ = leave() })
	return NewStream(ctx, queue.next, func() error {
		stopWatching()
		return leave()
	})
}

// decodeFrame decodes a frame's payload; an absent or null payload leaves the zero value.
func decodeFrame(raw json.RawMessage, into any) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, into)
}

// decodePayload decodes a frame's payload into a value of type t.
func decodePayload(t reflect.Type, raw json.RawMessage) (any, error) {
	value := reflect.New(t)
	if err := decodeFrame(raw, value.Interface()); err != nil {
		return nil, err
	}
	return value.Elem().Interface(), nil
}
