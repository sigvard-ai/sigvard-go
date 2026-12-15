package sigvard

import (
	"context"
	"io"
	"time"
)

// runFeedStream answers a stream that reads what already exists, then follows the live topics, drops what it already
// gave, and after a reconnect reads the gap before going live again. It ends when the subject ends (after
// one last read of the gap), when the client closes its live connections, or at once when follow is false. Where the
// live channel cannot be used it reads the gap every poll. Closing the stream leaves the topics; it never stops the
// subject.
func runFeedStream[T any](ctx context.Context, spec runFeedSpec[T], follow bool, poll time.Duration) *Stream[T] {
	if poll <= 0 {
		poll = 5 * time.Second
	}
	feedCtx, cancel := context.WithCancel(ctx)
	queue := newLiveQueue[T]()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer cancel()
		if err := runFeed(feedCtx, spec, follow, poll, queue.push); err != nil {
			queue.fail(err)
			return
		}
		queue.fail(io.EOF)
	}()
	return NewStream(ctx, queue.next, func() error {
		cancel()
		<-done
		return nil
	})
}

// runFeed gives the feed's items to give, in order, until the feed ends (nil) or fails.
func runFeed[T any](ctx context.Context, spec runFeedSpec[T], follow bool, poll time.Duration, give func(T)) error {
	listener := newRunFeedListener[T]()
	polling := false
	if follow {
		leave, err := spec.subscribe(ctx, listener)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			polling = true
		} else {
			defer func() { _ = leave() }()
		}
	}
	giveFresh := func(items []T) {
		for _, item := range items {
			if spec.fresh(item) {
				give(item)
			}
		}
	}
	history, err := spec.history(ctx)
	if err != nil {
		return err
	}
	giveFresh(history)
	if !follow {
		return nil
	}
	ended, err := spec.ended(ctx)
	if err != nil {
		return err
	}
	if ended {
		missed, err := spec.gap(ctx)
		giveFresh(missed)
		return err
	}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		event, ok := listener.next()
		if !ok {
			if polling {
				if err := sleepContext(ctx, poll); err != nil {
					return err
				}
				listener.gap()
				continue
			}
			select {
			case <-listener.signal:
			case <-ctx.Done():
			}
			continue
		}
		switch event.kind {
		case runFeedFailed:
			return event.err
		case runFeedClosed:
			return nil
		case runFeedItems:
			giveFresh(event.items)
			continue
		}
		ended := event.kind == runFeedEnded
		if !ended {
			if ended, err = spec.ended(ctx); err != nil {
				return err
			}
		}
		missed, err := spec.gap(ctx)
		if err != nil {
			return err
		}
		giveFresh(missed)
		if ended {
			return nil
		}
	}
}
