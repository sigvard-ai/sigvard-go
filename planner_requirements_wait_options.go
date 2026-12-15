package sigvard

import "time"

// RequirementsWaitOptions is what Planner.Requirements.WaitFor waits for. The deadline is the
// context's.
type RequirementsWaitOptions struct {
	// Until holds the statuses waited for; Terminal waits for any end (Ready or Failed). Default Ready. Requirements
	// that end Failed answer an *UnexpectedStatusError carrying them, with their FailureCode and FailureMessage.
	Until []RequirementsStatus
	// UntilFunc, when set, decides when the wait is done instead of Until.
	UntilFunc func(requirements *RequirementViewModel) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(requirements *RequirementViewModel)
	// PollInterval is the first pause between reads when polling. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads, and between reads while following the live topic. Default
	// 15 seconds.
	MaxPollInterval time.Duration
}
