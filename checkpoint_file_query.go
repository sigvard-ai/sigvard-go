package sigvard

// CheckpointFileQuery is which file of a save Checkpoints.File opens: nil fields are left to the platform.
type CheckpointFileQuery struct {
	// Variant is the form the file belongs to.
	Variant *string
	// Path is the file's path within the save, such as its card or its settings.
	Path *string
}
