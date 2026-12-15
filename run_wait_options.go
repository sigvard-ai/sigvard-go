package sigvard

import "time"

// RunWaitOptions is what Runs.WaitFor waits for. The deadline is the context's; ending the wait never
// stops the run: it trains, and costs, until it is cancelled.
type RunWaitOptions struct {
	// Until holds the statuses waited for; Terminal waits for any end. Default completed. A run that ends in a status
	// not waited for (a failed run with its Failure) answers an *UnexpectedStatusError carrying it.
	Until []RunStatus
	// UntilFunc, when set, decides when the wait is done instead of Until.
	UntilFunc func(run *RunDetailView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(run *RunDetailView)
	// PollInterval is the first pause between reads when polling. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads, and between reads while following the live topic. Default
	// 15 seconds.
	MaxPollInterval time.Duration
}
