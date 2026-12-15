package sigvard

import "time"

// HubPushWaitOptions is how Checkpoints.Hub.WaitFor waits. The deadline is the context's; ending the wait
// never stops the object.
type HubPushWaitOptions struct {
	// Until names the statuses waited for, "terminal" standing for any status a push ends in (completed, failed,
	// cancelled); default completed. When it ends in another status, the wait answers an *UnexpectedStatusError
	// carrying it.
	Until []string
	// UntilFunc, when set, decides when the wait is over instead of Until.
	UntilFunc func(push *HubPushView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(push *HubPushView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
