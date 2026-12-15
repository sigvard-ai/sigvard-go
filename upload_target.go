package sigvard

import "context"

// uploadTarget is the two calls of one kind of upload (a new dataset, or a dataset's next revision) that the upload
// engine makes around the parts: the start and the completion.
type uploadTarget struct {
	start    func(ctx context.Context, fileName string, size int64) (*DatasetUploadView, error)
	complete func(ctx context.Context, started *DatasetUploadView, fileName string, size int64) (*DatasetView, error)
}
