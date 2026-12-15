package sigvard

import "time"

// TopUpWaitOptions is how Billing.TopUps.WaitFor waits. The deadline is the context's.
type TopUpWaitOptions struct {
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(topUp *TopUpView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
