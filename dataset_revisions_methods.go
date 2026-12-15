package sigvard

import "context"

// The methods of client.Datasets.Revisions, the Go form of the TypeScript SDK's
// DatasetRevisionsResource.

// List answers the dataset's revisions, the current one marked.
func (s *DatasetRevisionsService) List(ctx context.Context, id string, opts ...RequestOption) ([]DatasetRevisionEntryView, error) {
	return s.client.Raw.ListDatasetRevisions(ctx, ListDatasetRevisionsParams{ID: id}, opts...)
}

// Switch switches the dataset to an earlier revision; a run trains on the revision the dataset reads at its launch.
func (s *DatasetRevisionsService) Switch(ctx context.Context, id string, revision int, opts ...RequestOption) (*DatasetView, error) {
	return s.client.Raw.SwitchDatasetRevision(ctx, SwitchDatasetRevisionParams{ID: id, Revision: revision}, opts...)
}

// Duplicate copies a revision as the dataset's next one.
func (s *DatasetRevisionsService) Duplicate(ctx context.Context, id string, revision int, opts ...RequestOption) (*DatasetView, error) {
	return s.client.Raw.DuplicateDatasetRevision(ctx, DuplicateDatasetRevisionParams{ID: id, Revision: revision}, opts...)
}

// Upload uploads a new corpus over the dataset as its next revision, in parts as Datasets.Upload does.
func (s *DatasetRevisionsService) Upload(ctx context.Context, id string, params DatasetUploadParams, opts ...RequestOption) (*DatasetView, error) {
	return uploadDataset(ctx, s.client, uploadTarget{
		start: func(ctx context.Context, fileName string, size int64) (*DatasetUploadView, error) {
			return s.client.Raw.StartDatasetRevisionUpload(ctx, StartDatasetRevisionUploadParams{ID: id,
				Body: &StartDatasetUploadRequest{FileName: &fileName, Bytes: &size}}, opts...)
		},
		complete: func(ctx context.Context, started *DatasetUploadView, fileName string, size int64) (*DatasetView, error) {
			return s.client.Raw.CompleteDatasetRevisionUpload(ctx, CompleteDatasetRevisionUploadParams{ID: id,
				Revision: started.Revision, Body: completeUploadRequest(started, fileName, size)}, opts...)
		},
	}, params, opts)
}

// Import imports data from the Hub, an address or a bucket as the dataset's next revision; Datasets.Imports.WaitFor
// follows it.
func (s *DatasetRevisionsService) Import(ctx context.Context, id string, source StartDatasetImportRequest, opts ...RequestOption) (*DatasetImportView, error) {
	return s.client.Raw.StartDatasetRevisionImport(ctx, StartDatasetRevisionImportParams{ID: id, Body: &source}, opts...)
}
