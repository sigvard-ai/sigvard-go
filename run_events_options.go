package sigvard

import "time"

// RunEventsOptions is what Runs.Events streams.
type RunEventsOptions struct {
	// Tail is how many of the latest lines to give before following. Default 100.
	Tail int
	// HistoryOnly reads the latest lines and ends; by default the stream follows the run live until it ends.
	// EventPages reads further back.
	HistoryOnly bool
	// PollInterval is how often to read what is new where the live channel cannot be used. Default 5 seconds.
	PollInterval time.Duration
}
