package sigvard

import (
	"context"
	"io"
	"sync"
)

// liveQueue holds the frames of a live subscription until they are read, in order: the hub's reader goroutine pushes
// and never waits, the stream's reader takes. After an end (io.EOF) or a failure, what was pushed before is still read
// first.
type liveQueue[T any] struct {
	mu     sync.Mutex
	items  []T
	err    error
	signal chan struct{}
}

func newLiveQueue[T any]() *liveQueue[T] {
	return &liveQueue[T]{signal: make(chan struct{}, 1)}
}

// push adds a frame; ignored once the queue ended.
func (q *liveQueue[T]) push(item T) {
	q.mu.Lock()
	if q.err == nil {
		q.items = append(q.items, item)
	}
	q.mu.Unlock()
	q.notify()
}

// fail ends the queue with err (io.EOF for a normal end); the first end holds.
func (q *liveQueue[T]) fail(err error) {
	q.mu.Lock()
	if q.err == nil {
		q.err = err
	}
	q.mu.Unlock()
	q.notify()
}

// next waits for the next frame; it answers the end once every frame was read, and the context's error when ctx ends.
func (q *liveQueue[T]) next(ctx context.Context) (T, error) {
	for {
		q.mu.Lock()
		if len(q.items) > 0 {
			item := q.items[0]
			var zero T
			q.items[0] = zero
			q.items = q.items[1:]
			q.mu.Unlock()
			return item, nil
		}
		err := q.err
		q.mu.Unlock()
		if err != nil {
			var zero T
			return zero, err
		}
		select {
		case <-q.signal:
		case <-ctx.Done():
			var zero T
			return zero, ctx.Err()
		}
	}
}

func (q *liveQueue[T]) notify() {
	select {
	case q.signal <- struct{}{}:
	default:
	}
}

// ended is the end a client's close gives its streams.
var errLiveEnded = io.EOF
