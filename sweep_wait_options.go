package sigvard

import "time"

// SweepWaitOptions is how Sweeps.WaitFor waits. The deadline is the context's; ending the wait never stops
// the sweep.
type SweepWaitOptions struct {
	// Until names the statuses waited for (planning, running, completed, cap_reached, deadline_reached, stopped,
	// failed), "terminal" standing for any status a sweep ends in; by default any normal end (completed, cap_reached,
	// deadline_reached), so that a sweep that ends stopped or failed answers an *UnexpectedStatusError carrying it.
	Until []string
	// UntilFunc, when set, decides when the wait is over instead of Until.
	UntilFunc func(sweep *SweepView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(sweep *SweepView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
