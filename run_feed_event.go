package sigvard

// runFeedEvent is one thing a feed's live subscription told it.
type runFeedEvent[T any] struct {
	kind  int
	items []T
	err   error
}
