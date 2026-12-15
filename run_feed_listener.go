package sigvard

import "sync"

// The kinds of what a feed's live subscription tells it.
const (
	runFeedItems = iota
	runFeedGap
	runFeedEnded
	runFeedFailed
	runFeedClosed
)

// runFeedListener holds what a feed's live subscription told it until the feed reads it, in order. Its methods are
// called on the connection's reader goroutine and never wait.
type runFeedListener[T any] struct {
	mu     sync.Mutex
	queue  []runFeedEvent[T]
	signal chan struct{}
}

func newRunFeedListener[T any]() *runFeedListener[T] {
	return &runFeedListener[T]{signal: make(chan struct{}, 1)}
}

// items hands over items of a pushed frame.
func (l *runFeedListener[T]) items(items []T) {
	l.put(runFeedEvent[T]{kind: runFeedItems, items: items})
}

// gap says something may have been missed (a reconnect): the feed reads the gap.
func (l *runFeedListener[T]) gap() { l.put(runFeedEvent[T]{kind: runFeedGap}) }

// ended says the subject ended: the feed reads the gap one last time and finishes.
func (l *runFeedListener[T]) ended() { l.put(runFeedEvent[T]{kind: runFeedEnded}) }

// fail says the subscription failed for good.
func (l *runFeedListener[T]) fail(err error) { l.put(runFeedEvent[T]{kind: runFeedFailed, err: err}) }

// closed says the client closed its live connections.
func (l *runFeedListener[T]) closed() { l.put(runFeedEvent[T]{kind: runFeedClosed}) }

func (l *runFeedListener[T]) put(event runFeedEvent[T]) {
	l.mu.Lock()
	pending := false
	if event.kind == runFeedGap {
		for _, queued := range l.queue {
			pending = pending || queued.kind == runFeedGap
		}
	}
	if !pending {
		l.queue = append(l.queue, event)
	}
	l.mu.Unlock()
	select {
	case l.signal <- struct{}{}:
	default:
	}
}

// next takes the oldest event; false when there is none.
func (l *runFeedListener[T]) next() (runFeedEvent[T], bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.queue) == 0 {
		return runFeedEvent[T]{}, false
	}
	event := l.queue[0]
	l.queue = l.queue[1:]
	return event, true
}
