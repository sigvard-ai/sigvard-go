package sigvard

// flowFeedEvent is what the live channel told a followed timeline: new entries, a gap to read again (a reconnect, or
// a poll), the client's close, or a final error.
type flowFeedEvent struct {
	items  []FlowTimelineEntryView
	gap    bool
	closed bool
	err    error
}
