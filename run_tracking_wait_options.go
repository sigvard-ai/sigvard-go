package sigvard

import "time"

// TrackingWaitOptions is what Runs.Exports.WaitForTracking waits for. The deadline is the context's.
type TrackingWaitOptions struct {
	// Until holds the statuses waited for; Terminal waits for any end (completed or failed). Default completed. An
	// export that ends failed answers an *UnexpectedStatusError carrying it.
	Until []string
	// UntilFunc, when set, decides when the wait is done instead of Until.
	UntilFunc func(export *TrackingExportView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(export *TrackingExportView)
	// PollInterval is the first pause between reads when polling. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads, and between reads while following the live topic. Default
	// 15 seconds.
	MaxPollInterval time.Duration
}
