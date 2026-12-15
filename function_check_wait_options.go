package sigvard

import "time"

// FunctionCheckTerminal is the wait target of Functions.WaitForCheck that is any verdict a check ends with:
// approved, rejected or failed.
const FunctionCheckTerminal FunctionCheckStatus = "terminal"

// FunctionCheckWaitOptions is how Functions.WaitForCheck waits. The deadline is the context's.
type FunctionCheckWaitOptions struct {
	// Until is the verdicts waited for (default approved), or FunctionCheckTerminal; a check that ends with another
	// verdict answers an *UnexpectedStatusError carrying the version.
	Until []FunctionCheckStatus
	// UntilFunc, when set, decides instead of Until.
	UntilFunc func(version *FunctionVersionView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(version *FunctionVersionView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
