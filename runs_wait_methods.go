package sigvard

import "context"

// WaitFor waits until the run reaches what options.Until names (by default completed) and answers it, following
// run:{id}:status live and reading the run again on every push (polling where the live channel cannot be used). A run
// that ends otherwise (a failed run with its Failure) answers an *UnexpectedStatusError carrying it; the context's
// deadline answers a *TimeoutError. Ending the wait never stops the run: it trains, and costs, until Cancel.
func (s *RunsService) WaitFor(ctx context.Context, runID string, options *RunWaitOptions) (*RunDetailView, error) {
	spec := runJobSpec[*RunDetailView]{
		read:      func(ctx context.Context) (*RunDetailView, error) { return s.Get(ctx, runID) },
		status:    runStatusOf,
		terminal:  runTerminalStatuses,
		describe:  "run " + runID,
		subscribe: s.client.topicChanges(TopicRunStatus.Pattern, runID),
		fallback:  string(RunStatusCompleted),
	}
	if options != nil {
		spec.until = runStatusTexts(options.Until)
		spec.untilFunc = options.UntilFunc
		spec.onUpdate = options.OnUpdate
		spec.pollInterval = options.PollInterval
		spec.maxPollInterval = options.MaxPollInterval
	}
	return runJobWait(ctx, spec)
}

// Watch answers the run's status as the hub pushes it, a frame on every change: the live topic run:{id}:status itself,
// once the hub confirmed the subscription. Close the stream when done; closing it never stops the run.
func (s *RunsService) Watch(ctx context.Context, runID string) (*Stream[RunStatusFrame], error) {
	return Subscribe(ctx, s.client.Events, TopicRunStatus, runID)
}

// runStatusOf answers a run's status as text ("" for none).
func runStatusOf(run *RunDetailView) string {
	if run == nil {
		return ""
	}
	return string(run.Status)
}
