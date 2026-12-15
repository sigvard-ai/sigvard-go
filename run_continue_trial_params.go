package sigvard

// ContinueTrialParams is what Runs.Trials.Continue needs: the spending limit of the whole run, required.
type ContinueTrialParams struct {
	// SpendCapUsd is the most the whole run may cost, in US dollars. Required.
	SpendCapUsd float64
}
