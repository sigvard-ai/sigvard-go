package sigvard

import "context"

// runFeedSpec is how runFeed reads a stream's history, follows it live and reads what it may have missed.
type runFeedSpec[T any] struct {
	// history reads what already exists, oldest first.
	history func(ctx context.Context) ([]T, error)
	// gap reads what may have been written since the last item given, oldest first; fresh drops what was given.
	gap func(ctx context.Context) ([]T, error)
	// ended reads whether the subject has ended, so that nothing more will come.
	ended func(ctx context.Context) (bool, error)
	// fresh is true for an item not given yet, and records it as given.
	fresh func(item T) bool
	// subscribe follows the live topics, telling the listener what comes; it answers how to leave them. A failure falls
	// back to polling gap.
	subscribe func(ctx context.Context, listener *runFeedListener[T]) (leave func() error, err error)
}
