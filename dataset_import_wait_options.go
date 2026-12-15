package sigvard

import "time"

// DatasetImportTerminal is the wait target of Datasets.Imports.WaitFor that is any status an import ends in:
// completed, failed or cancelled.
const DatasetImportTerminal = "terminal"

// DatasetImportWaitOptions is how Datasets.Imports.WaitFor waits. The deadline is the context's.
type DatasetImportWaitOptions struct {
	// Until is the statuses waited for (default completed), or DatasetImportTerminal; an import that ends in another
	// status answers an *UnexpectedStatusError carrying it.
	Until []string
	// UntilFunc, when set, decides instead of Until.
	UntilFunc func(job *DatasetImportView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(job *DatasetImportView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
