package sigvard

import "time"

// FlowTimelineOptions is how Flows.FollowTimeline reads. The zero value follows the flow live until the
// stream is closed or its context ends.
type FlowTimelineOptions struct {
	// NoFollow reads the timeline as it is and ends.
	NoFollow bool
	// PollInterval is how often what is new is read where the live channel cannot be used. Default 5 seconds.
	PollInterval time.Duration
}
