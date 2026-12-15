package webhooks

// Run is the run a run's event tells of. A value not known is nil.
type Run struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Status is the run's status when the event was told, such as running or completed.
	Status string `json:"status"`
	// Outcome is what happened, in a sentence.
	Outcome string `json:"outcome"`
	// Details is what else to know: the failure's causes and what to do, the offers refused.
	Details []string `json:"details"`
	// CostUsd is what the run cost so far, in US dollars; nil when not known.
	CostUsd   *float64 `json:"costUsd"`
	StartedAt *string  `json:"startedAt"`
	EndedAt   *string  `json:"endedAt"`
	// DurationSeconds runs from its first step to its end; nil while it has not ended.
	DurationSeconds *float64 `json:"durationSeconds"`
	StepsDone       int      `json:"stepsDone"`
	TotalSteps      *int     `json:"totalSteps"`
	// LowestValLoss is the lowest held-out loss of its trained weights; nil where it held no rows out.
	LowestValLoss *float64 `json:"lowestValLoss"`
	// BaselineValLoss is the base weights' held-out loss before the first step; nil where none was told.
	BaselineValLoss *float64 `json:"baselineValLoss"`
	// Link is the run's page in the portal.
	Link string `json:"link"`
	// Problem is set only in run.overfitting and run.diverged.
	Problem *RunProblem `json:"problem"`
	// Checkpoint is set only in run.checkpoint_saved.
	Checkpoint *Checkpoint `json:"checkpoint"`
}
