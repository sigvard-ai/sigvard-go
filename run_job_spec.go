package sigvard

import (
	"context"
	"time"
)

// runJobSpec is how runJobWait reads and judges one training object (a run, requirements, a tracker export), and what
// its caller asked to wait for.
type runJobSpec[T any] struct {
	// read reads the object as it is now.
	read func(ctx context.Context) (T, error)
	// status answers the object's status ("" for none).
	status func(object T) string
	// terminal holds the statuses the object ends in.
	terminal []string
	// describe is what is waited for, for the error's text.
	describe string
	// subscribe follows the object's live topic (Client.topicChanges); nil polls.
	subscribe func(ctx context.Context, changed func()) (stop func(), err error)
	// until holds the statuses waited for, Terminal for any end; empty takes fallback.
	until []string
	// untilFunc, when set, decides instead of until.
	untilFunc func(object T) bool
	// fallback is the status waited for when neither until nor untilFunc is given.
	fallback string
	// onUpdate is called with every state read.
	onUpdate func(object T)
	// pollInterval and maxPollInterval are the wait's pauses (WaitSpec).
	pollInterval, maxPollInterval time.Duration
}
