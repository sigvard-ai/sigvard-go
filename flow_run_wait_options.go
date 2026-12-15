package sigvard

import "time"

// FlowRunWaitOptions is how Flows.Runs.WaitFor waits. The deadline is the context's; ending the wait never
// stops the flow run.
type FlowRunWaitOptions struct {
	// Until names the statuses waited for (queued, running, waiting, paused, cancelling, completed, failed,
	// cancelled, stopped), "terminal" standing for any status a flow run ends in; default completed. A flow run that
	// ends in another status answers an *UnexpectedStatusError carrying it.
	Until []string
	// UntilFunc, when set, decides when the wait is over instead of Until.
	UntilFunc func(run *FlowRunView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(run *FlowRunView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
