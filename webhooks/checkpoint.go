package webhooks

// Checkpoint is the checkpoint a run.checkpoint_saved event tells of.
type Checkpoint struct {
	// Name is the save's name in the run.
	Name string `json:"name"`
	// Step is the training step it saved; nil where the event did not say.
	Step *int `json:"step"`
}
