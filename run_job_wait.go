package sigvard

import (
	"context"
	"slices"
)

// runJobWait waits until a training object reaches what its spec asks (by default spec.fallback) and answers it; it
// answers an *UnexpectedStatusError carrying the object when it ends in another status, and the context's error at
// its deadline or cancellation. Ending the wait never stops the object.
func runJobWait[T any](ctx context.Context, spec runJobSpec[T]) (T, error) {
	until := spec.until
	if len(until) == 0 {
		until = []string{spec.fallback}
	}
	done := func(object T) bool {
		if spec.untilFunc != nil {
			return spec.untilFunc(object)
		}
		status := spec.status(object)
		if slices.Contains(until, Terminal) && slices.Contains(spec.terminal, status) {
			return true
		}
		return slices.Contains(until, status)
	}
	return WaitFor(ctx, WaitSpec[T]{
		Read:            spec.read,
		Done:            done,
		Ended:           func(object T) bool { return slices.Contains(spec.terminal, spec.status(object)) },
		Status:          spec.status,
		Describe:        spec.describe,
		OnUpdate:        spec.onUpdate,
		Subscribe:       spec.subscribe,
		PollInterval:    spec.pollInterval,
		MaxPollInterval: spec.maxPollInterval,
	})
}

// runStatusTexts answers a list of statuses of any status type as text.
func runStatusTexts[S ~string](statuses []S) []string {
	texts := make([]string, len(statuses))
	for i, status := range statuses {
		texts[i] = string(status)
	}
	return texts
}
