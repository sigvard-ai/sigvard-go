package sigvard

import (
	"context"
	"slices"
	"time"
)

// statusWait is what waitForStatus follows: a training object (an export, a Hub push, a try-out, a scoring, a sweep, a
// flow run) read until it reaches the statuses waited for.
type statusWait[T any] struct {
	// read reads the object as it is now.
	read func(ctx context.Context) (T, error)
	// status answers the object's status.
	status func(object T) string
	// terminal holds the statuses the object ends in.
	terminal []string
	// describe names the object for the errors' text, such as "sweep s1".
	describe string
	// subscribe follows the object's live topic; nil: the wait polls.
	subscribe func(ctx context.Context, changed func()) (stop func(), err error)
}

// waitForStatus waits until the object reaches one of until's statuses ("terminal" standing for any of the terminal
// ones), or untilFunc holds when it is set; with neither, fallback's statuses. An object that ends in another status
// answers an *UnexpectedStatusError carrying it. Ending the wait (the context) never stops the object.
func waitForStatus[T any](ctx context.Context, job statusWait[T], until []string, untilFunc func(T) bool,
	fallback []string, onUpdate func(T), poll, maxPoll time.Duration) (T, error) {
	statuses := until
	if len(statuses) == 0 {
		statuses = fallback
	}
	done := func(object T) bool {
		if untilFunc != nil {
			return untilFunc(object)
		}
		status := job.status(object)
		for _, wanted := range statuses {
			if wanted == status || (wanted == "terminal" && slices.Contains(job.terminal, status)) {
				return true
			}
		}
		return false
	}
	return WaitFor(ctx, WaitSpec[T]{
		Read:            job.read,
		Done:            done,
		Ended:           func(object T) bool { return slices.Contains(job.terminal, job.status(object)) },
		Status:          job.status,
		Describe:        job.describe,
		OnUpdate:        onUpdate,
		Subscribe:       job.subscribe,
		PollInterval:    poll,
		MaxPollInterval: maxPoll,
	})
}
