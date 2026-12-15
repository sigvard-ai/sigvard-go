package sigvard

import "time"

// The two wait targets of Datasets.WaitFor that are not statuses of their own.
const (
	// DatasetReady is the default target: a run can train on the dataset, that is the file was read and the dataset is
	// neither failed nor deleted, whatever reading of the portal it is in.
	DatasetReady DatasetStatus = "ready"
	// DatasetTerminal waits until the dataset is no longer processing.
	DatasetTerminal DatasetStatus = "terminal"
)

// DatasetWaitOptions is how Datasets.WaitFor waits. The deadline is the context's: only a reading saved in
// the Datasets portal moves a dataset to analysed or out of processing, so a wait for anything but DatasetReady whose
// context has no deadline gives up after 30 minutes.
type DatasetWaitOptions struct {
	// Until is what is waited for: DatasetReady (the default), DatasetTerminal, or one or more named statuses; the wait
	// is over when any of them holds.
	Until []DatasetStatus
	// UntilFunc, when set, decides instead of Until.
	UntilFunc func(dataset *DatasetView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(dataset *DatasetView)
	// PollInterval is the first pause between reads. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads. Default 15 seconds.
	MaxPollInterval time.Duration
}
