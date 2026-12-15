package sigvard

import "net/http"

// SaveDownloadOptions is what Checkpoints.DownloadTo downloads and how. The zero value downloads the
// save in the form the platform picks, 4 ranges at a time.
type SaveDownloadOptions struct {
	// Variant is the form: the adapter, or the merged model where the save has one. Empty: the platform's default.
	Variant string
	// TrainingState adds the optimizer state, which only continues training.
	TrainingState bool
	// ExportID names a completed export of the save, downloaded instead of the save itself.
	ExportID string
	// Concurrency is how many byte ranges are fetched at once. Default 4.
	Concurrency int
	// Retries is how many times one range is fetched again after a passing failure. Default 3; a negative value
	// fetches each range once.
	Retries int
	// OnProgress is called after every piece written. It is called from several goroutines, one at a time.
	OnProgress func(progress DownloadProgress)
	// HTTPClient fetches the part links, which are signed storage links: the client's key and tokens are never sent
	// to them. Default http.DefaultClient.
	HTTPClient *http.Client
}
