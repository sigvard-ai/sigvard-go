package sigvard

import "context"

// The methods of client.Datasets.Hub, the Go form of the TypeScript SDK's DatasetHubResource: a
// look at the Hub's datasets before an import.

// Search searches the Hub's datasets by words, order and type; params may be nil.
func (s *DatasetHubService) Search(ctx context.Context, params *ListHubDatasetsParams, opts ...RequestOption) ([]HubDatasetCardView, error) {
	var p ListHubDatasetsParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.ListHubDatasets(ctx, p, opts...)
}

// Describe answers a Hub dataset: its configs and the Commit its revision (empty: the default branch) points to.
func (s *DatasetHubService) Describe(ctx context.Context, repository, revision string, opts ...RequestOption) (*HubDatasetView, error) {
	params := DescribeHubDatasetParams{Repository: &repository}
	if revision != "" {
		params.Revision = &revision
	}
	return s.client.Raw.DescribeHubDataset(ctx, params, opts...)
}

// Config answers a config's splits, at the Commit the description answered.
func (s *DatasetHubService) Config(ctx context.Context, params DescribeHubDatasetConfigParams, opts ...RequestOption) (*HubDatasetConfigView, error) {
	return s.client.Raw.DescribeHubDatasetConfig(ctx, params, opts...)
}

// Preview answers a few rows of one split.
func (s *DatasetHubService) Preview(ctx context.Context, params PreviewHubDatasetRowsParams, opts ...RequestOption) (*HubRowsPreviewView, error) {
	return s.client.Raw.PreviewHubDatasetRows(ctx, params, opts...)
}
