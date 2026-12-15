package sigvard

// DeployConfigFrame is what an endpoint serves and how, as the deploy:{id}:config topic pushes it: the current one on
// subscribe, then again whenever it moves (an adapter swap, a rename).
type DeployConfigFrame struct {
	DeployID string `json:"deployId"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	// Checkpoints are the checkpoints the endpoint serves.
	Checkpoints []DeployCheckpointView `json:"checkpoints"`
	Settings    DeploySettingsView     `json:"settings"`
	// Models are the names a call's model may give: the slug and the id, then each other checkpoint's name.
	Models []string `json:"models"`
	// PendingSwap says that an adapter swap waits for the machine's answer.
	PendingSwap bool `json:"pendingSwap"`
}
