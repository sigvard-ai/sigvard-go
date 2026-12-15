package sigvard

import (
	"context"
	"errors"
	"io"
	"iter"
	"sync"
)

// errStreamClosed is why a stream's context ends when its reader closes it.
var errStreamClosed = errors.New("sigvard: the stream was closed")

// Stream is a sequence that follows the live channel (a run's metrics, its console, a topic): it holds a subscription,
// so it is closed when it is no longer read.
//
//	metrics := client.Runs.Metrics(ctx, runID, nil)
//	defer metrics.Close()
//	for metrics.Next() {
//		point := metrics.Current()
//		...
//	}
//	if err := metrics.Err(); err != nil {
//		return err
//	}
//
// or `for point, err := range metrics.All()`. Closing a stream stops following, never the object followed.
type Stream[T any] struct {
	ctx       context.Context
	cancel    context.CancelCauseFunc
	receive   func(ctx context.Context) (T, error)
	closeOnce sync.Once
	closer    func() error
	closeErr  error
	current   T
	err       error
	done      bool
}

// NewStream answers a stream over receive, which answers the next item, io.EOF at the end, or another error; close
// (may be nil) ends the subscription and is called once. The stream's context is ctx: its end ends the stream.
func NewStream[T any](ctx context.Context, receive func(ctx context.Context) (T, error), close func() error) *Stream[T] {
	streamCtx, cancel := context.WithCancelCause(ctx)
	return &Stream[T]{ctx: streamCtx, cancel: cancel, receive: receive, closer: close}
}

// Next reads the next item; false at the end, after an error (see Err) or once closed.
func (s *Stream[T]) Next() bool {
	if s.done || errors.Is(context.Cause(s.ctx), errStreamClosed) {
		s.done = true
		return false
	}
	item, err := s.receive(s.ctx)
	if err != nil {
		s.done = true
		var zero T
		s.current = zero
		switch {
		case errors.Is(err, io.EOF):
		case s.ctx.Err() != nil:
			// Closed by the reader (an end, not an error), or its context ended.
			if !errors.Is(context.Cause(s.ctx), errStreamClosed) {
				s.err = contextError(s.ctx, "", "The stream")
			}
		default:
			s.err = err
		}
		return false
	}
	s.current = item
	return true
}

// Current answers the item Next read.
func (s *Stream[T]) Current() T {
	return s.current
}

// Err answers what ended the stream, nil when it ended normally or was closed.
func (s *Stream[T]) Err() error {
	return s.err
}

// Close ends the subscription; it is safe to call more than once and from another goroutine than the reader's.
func (s *Stream[T]) Close() error {
	s.closeOnce.Do(func() {
		s.cancel(errStreamClosed)
		if s.closer != nil {
			s.closeErr = s.closer()
		}
	})
	return s.closeErr
}

// All answers the items as an iterator, the error that ended the stream as its last pair; the stream is closed when
// the loop ends, however it ends.
func (s *Stream[T]) All() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		defer s.Close()
		for s.Next() {
			if !yield(s.current, nil) {
				return
			}
		}
		if s.err != nil {
			var zero T
			yield(zero, s.err)
		}
	}
}
