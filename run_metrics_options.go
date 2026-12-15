package sigvard

import "time"

// RunMetricsOptions is what Runs.Metrics streams.
type RunMetricsOptions struct {
	// Names keeps only these series; every series when empty.
	Names []string
	// SinceStep starts at this step; the first by default.
	SinceStep int
	// HistoryOnly reads what was logged and ends; by default the stream follows the run live until it ends.
	HistoryOnly bool
	// PollInterval is how often to read what is new where the live channel cannot be used. Default 5 seconds.
	PollInterval time.Duration
}
