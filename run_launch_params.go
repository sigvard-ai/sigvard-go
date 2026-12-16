package sigvard

// LaunchParams is what Runs.Launch needs: the offer the caller picked and both spending limits, each
// required, and the draft's stamp; the rest of the queue request as the API takes it.
type LaunchParams struct {
	// OfferID is the ID of the offer the caller picked from Planner.Offers. Required: the SDK never picks a machine by
	// itself.
	OfferID string
	// SpendCapUsd is the most the run may cost over every machine it rents, in US dollars; a launch whose plan costs
	// more is refused. Required.
	SpendCapUsd float64
	// MaxDurationMinutes is the run's time limit in minutes: the platform stops it, with its saves kept, when it is
	// reached. Required.
	MaxDurationMinutes int
	// DraftStamp is the draft's Stamp as the caller read it (RunDraftView.Stamp): the launch is refused when the draft
	// holds anything else meanwhile. Empty sends none.
	DraftStamp string
	// Queue holds the rest of the queue request as the API takes it (Fallbacks, the plan's Estimate, StopOnStall, ...).
	// A launch the sanity check of the run's settings flags is refused with LAUNCH_NEEDS_CONFIRMATION, each check on a
	// line of its own; Queue.Confirm set to true launches it as it is.
	// Its OfferID, SpendCapUsd, MaxDurationMinutes and DraftStamp are ignored: the fields above give them.
	Queue QueueRunRequest
}
