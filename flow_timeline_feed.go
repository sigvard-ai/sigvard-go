package sigvard

import (
	"context"
	"io"
	"slices"
	"strings"
	"sync"
	"time"
)

// flowTimelineFeed reads a flow's timeline, then follows flow:{id}:timeline: it gives what it holds,
// oldest first, then each new entry as the topic pushes it, with a reconnect's gap read again and nothing given twice.
// Until the hub confirmed the subscription, and where the live channel cannot be used at all, it polls. A flow does not
// end, so the feed ends only when its stream is closed, its context ends or the client closes its live connections.
type flowTimelineFeed struct {
	read         func(ctx context.Context) ([]FlowTimelineEntryView, error)
	subscribe    func(ctx context.Context, put func(flowFeedEvent)) (leave func() error, err error)
	follow       bool
	pollInterval time.Duration

	mu     sync.Mutex
	events []flowFeedEvent
	signal chan struct{}
	leave  func() error
	left   bool
	live   bool

	// The reader's own state: only receive touches it.
	started bool
	done    bool
	buffer  []FlowTimelineEntryView
	seen    map[string]bool
}

func newFlowTimelineFeed() *flowTimelineFeed {
	return &flowTimelineFeed{signal: make(chan struct{}, 1), seen: map[string]bool{}}
}

// put queues what the live channel told; a gap already waiting is not queued twice. It never blocks.
func (f *flowTimelineFeed) put(event flowFeedEvent) {
	f.mu.Lock()
	if event.gap && slices.ContainsFunc(f.events, func(pending flowFeedEvent) bool { return pending.gap }) {
		f.mu.Unlock()
		return
	}
	f.events = append(f.events, event)
	f.mu.Unlock()
	select {
	case f.signal <- struct{}{}:
	default:
	}
}

func (f *flowTimelineFeed) take() (flowFeedEvent, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.events) == 0 {
		return flowFeedEvent{}, false
	}
	event := f.events[0]
	f.events = f.events[1:]
	return event, true
}

// close leaves the topic, once; a subscription that is confirmed after it is left at once.
func (f *flowTimelineFeed) close() error {
	f.mu.Lock()
	f.left = true
	leave := f.leave
	f.leave = nil
	f.mu.Unlock()
	if leave != nil {
		return leave()
	}
	return nil
}

// receive answers the next entry, io.EOF at the end.
func (f *flowTimelineFeed) receive(ctx context.Context) (FlowTimelineEntryView, error) {
	var zero FlowTimelineEntryView
	for {
		if len(f.buffer) > 0 {
			entry := f.buffer[0]
			f.buffer = f.buffer[1:]
			return entry, nil
		}
		if f.done {
			return zero, io.EOF
		}
		if !f.started {
			f.started = true
			if f.follow {
				go f.listen(ctx)
			}
			if err := f.readAll(ctx); err != nil {
				return zero, err
			}
			f.done = !f.follow
			continue
		}
		event, ok := f.take()
		if !ok {
			if err := f.wait(ctx); err != nil {
				return zero, err
			}
			continue
		}
		switch {
		case event.err != nil:
			return zero, event.err
		case event.closed:
			f.done = true
		case event.gap:
			if err := f.readAll(ctx); err != nil {
				return zero, err
			}
		default:
			f.keep(event.items)
		}
	}
}

// wait waits for what the live channel tells; until the subscription is confirmed, at most the poll interval, after
// which it queues a gap to read.
func (f *flowTimelineFeed) wait(ctx context.Context) error {
	f.mu.Lock()
	live := f.live
	f.mu.Unlock()
	if live {
		select {
		case <-f.signal:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	timer := time.NewTimer(f.pollInterval)
	defer timer.Stop()
	select {
	case <-f.signal:
	case <-timer.C:
		f.put(flowFeedEvent{gap: true})
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

// listen subscribes to the topic in the background (the hub may take a while, or never answer); once confirmed it
// queues a gap, so that what came between the first reading and the subscription is read. Where the topic cannot be
// followed the feed goes on polling.
func (f *flowTimelineFeed) listen(ctx context.Context) {
	leave, err := f.subscribe(ctx, f.put)
	if err != nil {
		return
	}
	f.mu.Lock()
	if f.left {
		f.mu.Unlock()
		_ = leave()
		return
	}
	f.leave = leave
	f.live = true
	f.mu.Unlock()
	f.put(flowFeedEvent{gap: true})
}

func (f *flowTimelineFeed) readAll(ctx context.Context) error {
	entries, err := f.read(ctx)
	if err != nil {
		return err
	}
	f.keep(entries)
	return nil
}

// keep queues the entries not given yet, oldest first.
func (f *flowTimelineFeed) keep(entries []FlowTimelineEntryView) {
	for _, entry := range oldestFirst(entries) {
		key := strings.Join([]string{entry.At, entry.Kind, entry.Stage, entry.FlowRunID, entry.Text}, "\x00")
		if f.seen[key] {
			continue
		}
		f.seen[key] = true
		f.buffer = append(f.buffer, entry)
	}
}

// oldestFirst answers the entries sorted by their time, oldest first; an entry whose time cannot be read keeps its
// place among those of the same (zero) time.
func oldestFirst(entries []FlowTimelineEntryView) []FlowTimelineEntryView {
	sorted := slices.Clone(entries)
	at := func(entry FlowTimelineEntryView) time.Time {
		parsed, _ := time.Parse(time.RFC3339Nano, entry.At)
		return parsed
	}
	slices.SortStableFunc(sorted, func(a, b FlowTimelineEntryView) int { return at(a).Compare(at(b)) })
	return sorted
}
