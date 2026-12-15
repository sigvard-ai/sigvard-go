package sigvard

// CheckpointDownloadQuery is which form of a save Checkpoints.Download links: nil fields are left to the platform.
type CheckpointDownloadQuery struct {
	// Variant is the form: the adapter, or the merged model where the save has one.
	Variant *string
	// TrainingState adds the optimizer state, which only continues training.
	TrainingState *bool
}
