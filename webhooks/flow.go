package webhooks

// Flow is the post-training flow a flow's event tells of.
type Flow struct {
	// ID is the flow's id.
	ID string `json:"id"`
	// RunID is the flow run's id.
	RunID string `json:"runId"`
	// Name is the flow's name when it was launched.
	Name string `json:"name"`
	// Status is the flow run's state when it is told, such as running or completed.
	Status string `json:"status"`
	// Stage is the stage it happened to; nil for the flow itself.
	Stage *string `json:"stage"`
	// Outcome is what happened, in a sentence.
	Outcome string `json:"outcome"`
	// Details is what else to know to act on it.
	Details []string `json:"details"`
	// SpentUsd is what the flow's stages were billed so far, in US dollars.
	SpentUsd float64 `json:"spentUsd"`
	// BudgetUsd is the flow's budget in US dollars; nil where it sets none.
	BudgetUsd *float64 `json:"budgetUsd"`
	// Link is the flow's page in the portal.
	Link string `json:"link"`
}
