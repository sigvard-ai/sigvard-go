package sigvard

import "time"

// DatasetUploadParams is an upload of a file as a dataset (Datasets.Upload), or as a dataset's next revision
// (Datasets.Revisions.Upload). Cancelling the call's context stops the upload; the started upload is then
// abandoned.
type DatasetUploadParams struct {
	// File is what is sent: FileFromPath, or a reader with its name and size.
	File File
	// OnProgress is called after every part the platform took, one call at a time. Optional.
	OnProgress func(progress UploadProgress)
	// Concurrency is how many parts are sent at once. Default 4.
	Concurrency int
	// PartRetries is how many times one part is sent again after a passing failure (the connection, a timeout, the
	// server, the rate limit). Default 3; Ptr(0) sends each part once.
	PartRetries *int
	// PartTimeout is the time one part may take. Default: the client's timeout.
	PartTimeout time.Duration
}
