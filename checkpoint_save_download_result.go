package sigvard

// SaveDownloadResult is a finished Checkpoints.DownloadTo: what the platform answered, and the paths of the files
// written.
type SaveDownloadResult struct {
	Download *CheckpointDownloadView
	Files    []string
}
