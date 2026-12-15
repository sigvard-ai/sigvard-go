package webhooks

// RunProblem is what a run said of its problem, in a run.overfitting or run.diverged event.
type RunProblem struct {
	// Step is the step the verdict names; nil where it names none.
	Step *int `json:"step"`
	// Text is the verdict as the run said it.
	Text string `json:"text"`
}
