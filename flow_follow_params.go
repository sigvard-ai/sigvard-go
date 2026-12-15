package sigvard

// FlowFollowParams is what a rerun, a resume from a stage or a fork of an ended flow run needs: each starts a new flow
// run that spends money, so the caller names the budget it runs with (FlowBudget); the SDK checks it against the
// Settings sent, or against the run it follows, before anything is sent. A rerun takes only Note: it runs with the
// followed run's own settings. The other fields are those of the API's FlowFollowRequest.
type FlowFollowParams struct {
	FlowBudget
	// Stage is the stage a resume or a fork starts from.
	Stage *string
	// Settings are the new flow run's settings for a resume or a fork; nil: the followed run's. A rerun ignores them.
	Settings *FlowSettings
	// Name is a fork's name.
	Name *string
	// Note is a note on the new flow run.
	Note *string
}
