package sigvard

import "time"

// ScoringWaitOptions is how Evaluation.Scorings.WaitFor waits. The deadline is the context's; ending the
// wait never stops the scoring.
type ScoringWaitOptions struct {
	// Until names the statuses waited for, "terminal" standing for any status a scoring ends in (completed, released,
	// failed, cancelled, stopped); default completed. When it ends in another status, the wait answers an
	// *UnexpectedStatusError carrying it.
	Until []string
	// UntilFunc, when set, decides when the wait is over instead of Until.
	UntilFunc func(scoring *ComparisonScoringView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(scoring *ComparisonScoringView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
