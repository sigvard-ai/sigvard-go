package sigvard

import (
	"context"
	"slices"
)

// The methods of client.Datasets.Imports, the Go form of the TypeScript SDK's
// DatasetImportsResource.

// datasetImportEnds holds the statuses an import ends in.
var datasetImportEnds = []string{"completed", "failed", "cancelled"}

// List answers the organization's imports.
func (s *DatasetImportsService) List(ctx context.Context, opts ...RequestOption) ([]DatasetImportView, error) {
	return s.client.Raw.ListDatasetImports(ctx, opts...)
}

// Get answers one import as it is now.
func (s *DatasetImportsService) Get(ctx context.Context, importID string, opts ...RequestOption) (*DatasetImportView, error) {
	return s.client.Raw.GetDatasetImport(ctx, GetDatasetImportParams{ImportID: importID}, opts...)
}

// Cancel cancels a queued or running import.
func (s *DatasetImportsService) Cancel(ctx context.Context, importID string, opts ...RequestOption) (*DatasetImportView, error) {
	return s.client.Raw.CancelDatasetImport(ctx, CancelDatasetImportParams{ImportID: importID}, opts...)
}

// WaitFor waits until the import is completed (or what options.Until names) and answers it; it answers an
// *UnexpectedStatusError carrying the import and its FailureMessage when it ends otherwise (failed or cancelled). It
// follows the organization's live topic of imports, reading at its longest interval where that cannot be followed;
// ending the wait stops the waiting, not the import. options may be nil.
func (s *DatasetImportsService) WaitFor(ctx context.Context, importID string, options *DatasetImportWaitOptions) (*DatasetImportView, error) {
	var o DatasetImportWaitOptions
	if options != nil {
		o = *options
	}
	until := o.Until
	if len(until) == 0 {
		until = []string{"completed"}
	}
	ended := func(job *DatasetImportView) bool { return job != nil && slices.Contains(datasetImportEnds, job.Status) }
	spec := WaitSpec[*DatasetImportView]{
		Read: func(ctx context.Context) (*DatasetImportView, error) { return s.Get(ctx, importID) },
		Done: func(job *DatasetImportView) bool {
			if job == nil {
				return false
			}
			if o.UntilFunc != nil {
				return o.UntilFunc(job)
			}
			return slices.Contains(until, job.Status) || (slices.Contains(until, DatasetImportTerminal) && ended(job))
		},
		Ended: ended,
		Status: func(job *DatasetImportView) string {
			if job == nil {
				return ""
			}
			return job.Status
		},
		Describe:        "dataset import " + importID,
		OnUpdate:        o.OnUpdate,
		Subscribe:       s.client.topicChanges(TopicOrgDatasetImports.Pattern),
		PollInterval:    o.PollInterval,
		MaxPollInterval: o.MaxPollInterval,
	}
	return WaitFor(ctx, spec)
}
