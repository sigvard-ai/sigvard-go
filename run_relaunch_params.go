package sigvard

// RelaunchParams is what Runs.Relaunch needs: both spending limits of the run, each required; the rest of
// the relaunch request (the offer, the step to roll back before, ...) as the API takes it.
type RelaunchParams struct {
	// SpendCapUsd is the run's spend cap in US dollars: the most the whole run may cost, what its earlier attempts spent
	// included (not the new attempt alone), so it must leave room above what the run already spent. Required.
	SpendCapUsd float64
	// MaxDurationMinutes is the run's whole time limit in minutes, not the new attempt's: the time the run already ran
	// (pauses included) counts toward it, so it must leave at least 10 more minutes than the run has already run.
	// Required.
	MaxDurationMinutes int
	// Relaunch holds the rest of the relaunch request as the API takes it (OfferID, RollbackBeforeStep,
	// LearningRateScale, StopOnStall). Its SpendCapUsd and MaxDurationMinutes are ignored: the fields above give them.
	Relaunch RelaunchRunRequest
}
