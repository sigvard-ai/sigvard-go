package sigvard

import (
	"context"
	"math"
	"time"
)

// WaitFor waits until an object is done: it reads the object at once, then after every live push or,
// without one, at an interval growing from 2 to 15 seconds; it answers the object when Done holds, an
// *UnexpectedStatusError carrying the object when it Ended otherwise, a *TimeoutError at the context's deadline and a
// *CanceledError when the context is cancelled. Ending a wait stops the waiting, never the object: a run keeps training,
// and costing, until it is cancelled.
func WaitFor[T any](ctx context.Context, spec WaitSpec[T]) (T, error) {
	var zero T
	first := spec.PollInterval
	if first <= 0 {
		first = 2 * time.Second
	}
	most := spec.MaxPollInterval
	if most <= 0 {
		most = 15 * time.Second
	}
	waitCtx, stopWait := context.WithCancel(ctx)
	defer stopWait()

	changed := make(chan struct{}, 1)
	push := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	if spec.Subscribe != nil {
		stop, err := spec.Subscribe(waitCtx, push)
		if err != nil {
			return zero, err
		}
		if stop != nil {
			defer stop()
		}
	}

	interval := first
	for {
		if ctx.Err() != nil {
			return zero, contextError(ctx, "", "The wait for "+spec.Describe)
		}
		// A push that comes while the object is read is kept: the next read follows it at once.
		select {
		case <-changed:
		default:
		}
		object, err := spec.Read(waitCtx)
		if err != nil {
			return zero, err
		}
		if spec.OnUpdate != nil {
			spec.OnUpdate(object)
		}
		if spec.Done(object) {
			return object, nil
		}
		if spec.Ended != nil && spec.Ended(object) {
			status := ""
			if spec.Status != nil {
				status = spec.Status(object)
			}
			ended := status
			if ended == "" {
				ended = "something else"
			}
			return zero, &UnexpectedStatusError{
				ErrorInfo:    &ErrorInfo{Message: spec.Describe + " ended as " + ended + "."},
				Object:       object,
				ObjectStatus: status,
			}
		}
		pause := interval
		if spec.Subscribe != nil {
			pause = most
		}
		if deadline, ok := ctx.Deadline(); ok {
			left := time.Until(deadline)
			if left <= 0 {
				return zero, &TimeoutError{&ErrorInfo{Message: spec.Describe + " was not done in time.",
					Cause: context.DeadlineExceeded}}
			}
			pause = min(pause, left)
		}
		timer := time.NewTimer(pause)
		select {
		case <-timer.C:
		case <-changed:
		case <-ctx.Done():
		}
		timer.Stop()
		interval = min(most, time.Duration(math.Round(float64(interval)*1.5)))
	}
}
