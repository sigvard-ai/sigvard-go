package sigvard

import (
	"context"
	"slices"
	"time"
)

// The methods of client.Datasets, the Go form of the TypeScript SDK's DatasetsResource.

// datasetPortalReadingWait bounds a wait for a status only a person's reading in the Datasets portal reaches, when the
// context has no deadline of its own.
var datasetPortalReadingWait = 30 * time.Minute

// List answers the organization's datasets, whole.
func (s *DatasetsService) List(ctx context.Context, opts ...RequestOption) ([]DatasetView, error) {
	return s.client.Raw.ListDatasets(ctx, opts...)
}

// Page reads the dataset catalogue page by page, with a tab, a search, a sort and the page size (params may be nil;
// its Offset is where the reading starts).
//
//	for dataset, err := range client.Datasets.Page(&sigvard.ListDatasetPageParams{Q: sigvard.Ptr("chat")}).All(ctx) {
func (s *DatasetsService) Page(params *ListDatasetPageParams, opts ...RequestOption) *Pager[DatasetView, int] {
	var p ListDatasetPageParams
	if params != nil {
		p = *params
	}
	return NewPager(func(ctx context.Context, offset *int) (Page[DatasetView, int], error) {
		page := p
		page.Offset = offset
		answer, err := s.client.Raw.ListDatasetPage(ctx, page, opts...)
		if err != nil || answer == nil {
			return Page[DatasetView, int]{}, err
		}
		result := Page[DatasetView, int]{Items: answer.Items}
		if answer.Next != nil && *answer.Next > 0 {
			result.Next = answer.Next
		}
		return result, nil
	}, p.Offset)
}

// Get answers one dataset as it is now; DatasetStatusOf(dataset.Status) names its status.
func (s *DatasetsService) Get(ctx context.Context, id string, opts ...RequestOption) (*DatasetView, error) {
	return s.client.Raw.GetDataset(ctx, GetDatasetParams{ID: id}, opts...)
}

// Search is the unified search over the organization's datasets.
func (s *DatasetsService) Search(ctx context.Context, params SearchDatasetsParams, opts ...RequestOption) (*DatasetsServiceSearchResults, error) {
	return s.client.Raw.SearchDatasets(ctx, params, opts...)
}

// Upload uploads a file as a new dataset: the start, its parts with 4 at a time, each sent again alone
// after a passing failure, and the completion; it answers the dataset, then WaitFor reads it until it is ready. A
// cancelled context or a final failure abandons the upload. The daily upload limit answers a *RefusedError with its
// code.
func (s *DatasetsService) Upload(ctx context.Context, params DatasetUploadParams, opts ...RequestOption) (*DatasetView, error) {
	return uploadDataset(ctx, s.client, uploadTarget{
		start: func(ctx context.Context, fileName string, size int64) (*DatasetUploadView, error) {
			return s.client.Raw.StartDatasetUpload(ctx, StartDatasetUploadParams{
				Body: &StartDatasetUploadRequest{FileName: &fileName, Bytes: &size}}, opts...)
		},
		complete: func(ctx context.Context, started *DatasetUploadView, fileName string, size int64) (*DatasetView, error) {
			return s.client.Raw.CompleteDatasetUpload(ctx, CompleteDatasetUploadParams{ID: started.DatasetID,
				Body: completeUploadRequest(started, fileName, size)}, opts...)
		},
	}, params, opts)
}

// Import starts an import (Kind huggingface, url or bucket); it is queued at once. Imports.WaitFor follows it; a
// completed import names the DatasetID and the Revision it made.
func (s *DatasetsService) Import(ctx context.Context, source StartDatasetImportRequest, opts ...RequestOption) (*DatasetImportView, error) {
	return s.client.Raw.StartDatasetImport(ctx, StartDatasetImportParams{Body: &source}, opts...)
}

// DescribeBucket lists what a private bucket holds at an object or a prefix, with credentials for this call only.
func (s *DatasetsService) DescribeBucket(ctx context.Context, source BucketSourceRequest, opts ...RequestOption) (*BucketListingView, error) {
	return s.client.Raw.DescribePrivateBucket(ctx, DescribePrivateBucketParams{Body: &source}, opts...)
}

// Rename renames a dataset.
func (s *DatasetsService) Rename(ctx context.Context, id, name string, opts ...RequestOption) error {
	return s.client.Raw.RenameDataset(ctx, RenameDatasetParams{ID: id, Body: &RenameDatasetRequest{Name: &name}}, opts...)
}

// Delete removes a dataset from the organization's datasets.
func (s *DatasetsService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.Raw.ForgetDataset(ctx, ForgetDatasetParams{ID: id}, opts...)
}

// Rows reads the dataset's rows page by page (Offset and Limit, 100 rows a page by default) until the total, with a
// search and a sort; options may be nil.
//
//	for row, err := range client.Datasets.Rows(id, nil).All(ctx) {
func (s *DatasetsService) Rows(id string, options *DatasetRowsOptions, opts ...RequestOption) *Pager[DatasetRowView, int] {
	var o DatasetRowsOptions
	if options != nil {
		o = *options
	}
	limit := o.Limit
	if limit <= 0 {
		limit = 100
	}
	first := max(o.Offset, 0)
	return NewPager(func(ctx context.Context, cursor *int) (Page[DatasetRowView, int], error) {
		offset := int64(first)
		if cursor != nil {
			offset = int64(*cursor)
		}
		params := GetDatasetRowsParams{ID: id, Offset: &offset, Limit: &limit}
		if o.Search != "" {
			params.Search = &o.Search
		}
		if o.Sort != "" {
			params.Sort = &o.Sort
		}
		if o.Desc {
			params.Desc = &o.Desc
		}
		answer, err := s.client.Raw.GetDatasetRows(ctx, params, opts...)
		if err != nil || answer == nil {
			return Page[DatasetRowView, int]{}, err
		}
		at := offset
		if answer.Offset > 0 {
			at = answer.Offset
		}
		result := Page[DatasetRowView, int]{Items: answer.Rows}
		if reached := at + int64(len(answer.Rows)); reached < answer.Total {
			next := int(reached)
			result.Next = &next
		}
		return result, nil
	}, &first)
}

// Query filters and sorts the rows.
func (s *DatasetsService) Query(ctx context.Context, id string, request DatasetRowsQueryRequest, opts ...RequestOption) (*DatasetRowsQueryView, error) {
	return s.client.Raw.QueryDatasetRows(ctx, QueryDatasetRowsParams{ID: id, Body: &request}, opts...)
}

// SQL runs one read-only SELECT over the table rows, of a revision (nil: the current one).
func (s *DatasetsService) SQL(ctx context.Context, id, sql string, revision *int, opts ...RequestOption) (*DatasetRowsSqlView, error) {
	return s.client.Raw.RunDatasetRowsSql(ctx, RunDatasetRowsSqlParams{ID: id,
		Body: &DatasetRowsSqlRequest{SQL: &sql, Revision: revision}}, opts...)
}

// Analyze measures the rows with a model's tokenizer for one training method and answers the measurement. Give
// Tokenizer (the Hub repository, usually the model to train) and TokenizerRevision, its commit (a model added to the
// organization carries it as Sha): without it the API refuses the call (TOKENIZER_REVISION_REQUIRED).
//
// The call waits for the whole measurement (minutes for a large dataset: give the context a deadline and
// WithRequestTimeout), unless Brief is set: then it answers within seconds and, while the measurement goes on, answers
// a *RefusedError MEASUREMENT_RUNNING; ask again with the same fields to join it (MeasurementProgress says how far it
// is). A measurement kept for the same corpus, tokenizer commit, objective, trim and columns answers at once.
//
// Intent (a goal in words) also sets the dataset processing until a reading against that goal is saved in the
// Datasets portal; leave it out unless someone will finish that reading there.
func (s *DatasetsService) Analyze(ctx context.Context, id string, request AnalyzeDatasetRequest, opts ...RequestOption) (*DatasetAnalysisView, error) {
	return s.client.Raw.AnalyzeDataset(ctx, AnalyzeDatasetParams{ID: id, Body: &request}, opts...)
}

// MeasurementProgress answers how far the running measurement with a tokenizer has come, or when the corpus was
// measured with it; it starts nothing. tokenizerRevision may be empty.
func (s *DatasetsService) MeasurementProgress(ctx context.Context, id, tokenizer, tokenizerRevision string, opts ...RequestOption) (*DatasetMeasurementProgressView, error) {
	params := GetDatasetMeasurementProgressParams{ID: id, Tokenizer: tokenizer}
	if tokenizerRevision != "" {
		params.TokenizerRevision = &tokenizerRevision
	}
	return s.client.Raw.GetDatasetMeasurementProgress(ctx, params, opts...)
}

// ContinueEncoding continues a dataset whose upload paused on text that is not UTF-8 (Encoding.Decision is pending):
// the invalid bytes are dropped and the dataset is kept. To refuse it instead, Delete it.
func (s *DatasetsService) ContinueEncoding(ctx context.Context, id string, opts ...RequestOption) (*DatasetView, error) {
	return s.client.Raw.ContinueCorpusEncoding(ctx, ContinueCorpusEncodingParams{ID: id}, opts...)
}

// Analysis answers what the analysis found so far.
func (s *DatasetsService) Analysis(ctx context.Context, id string, opts ...RequestOption) (*DatasetAnalysisView, error) {
	return s.client.Raw.GetDatasetAnalysis(ctx, GetDatasetAnalysisParams{ID: id}, opts...)
}

// Quality answers the quality check of a revision (nil: the current one): exact and near duplicates, broken rows.
func (s *DatasetsService) Quality(ctx context.Context, id string, revision *int, opts ...RequestOption) (*DatasetQualityView, error) {
	return s.client.Raw.CheckDatasetQuality(ctx, CheckDatasetQualityParams{ID: id,
		Body: &CheckDatasetQualityRequest{Revision: revision}}, opts...)
}

// Clean writes the next revision without what the request drops; the old revision stays.
func (s *DatasetsService) Clean(ctx context.Context, id string, request CleanDatasetRevisionRequest, opts ...RequestOption) (*DatasetView, error) {
	return s.client.Raw.CleanDatasetRevision(ctx, CleanDatasetRevisionParams{ID: id, Body: &request}, opts...)
}

// Correct corrects one row by hand.
func (s *DatasetsService) Correct(ctx context.Context, id string, request AddCorrectedRowRequest, opts ...RequestOption) (*DatasetView, error) {
	return s.client.Raw.AddCorrectedDatasetRow(ctx, AddCorrectedDatasetRowParams{ID: id, Body: &request}, opts...)
}

// PersonalData answers the personal data found in the dataset.
func (s *DatasetsService) PersonalData(ctx context.Context, id string, opts ...RequestOption) (*DatasetPersonalDataView, error) {
	return s.client.Raw.GetDatasetPersonalData(ctx, GetDatasetPersonalDataParams{ID: id}, opts...)
}

// MarkNotPersonal marks findings of the personal-data check as not personal.
func (s *DatasetsService) MarkNotPersonal(ctx context.Context, id string, request MarkNotPersonalRequest, opts ...RequestOption) error {
	return s.client.Raw.MarkNotPersonal(ctx, MarkNotPersonalParams{ID: id, Body: &request}, opts...)
}

// Limits answers the organization's upload and import limits.
func (s *DatasetsService) Limits(ctx context.Context, opts ...RequestOption) (*DatasetLimitsView, error) {
	return s.client.Raw.GetDatasetLimits(ctx, opts...)
}

// WaitFor waits until the dataset is ready to train on (or what options.Until names) and answers it; it answers an
// *UnexpectedStatusError carrying the dataset when it failed or was deleted instead. A dataset that exists is ready at
// once, whatever reading of the portal it is in (an upload answers it read; an import's dataset exists once the import
// completes: Imports.WaitFor). Only a reading saved in the Datasets portal moves a dataset to analysed or out of
// processing, so any other wait gives up after 30 minutes unless the context has a deadline of its own. It follows the
// live topic dataset:{id}:detail, reading at its longest interval where that cannot be followed; ending the wait stops
// the waiting only. options may be nil.
func (s *DatasetsService) WaitFor(ctx context.Context, id string, options *DatasetWaitOptions) (*DatasetView, error) {
	var o DatasetWaitOptions
	if options != nil {
		o = *options
	}
	until := o.Until
	if len(until) == 0 {
		until = []DatasetStatus{DatasetReady}
	}
	if o.UntilFunc != nil || !slices.Equal(until, []DatasetStatus{DatasetReady}) {
		if _, bounded := ctx.Deadline(); !bounded {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, datasetPortalReadingWait)
			defer cancel()
		}
	}
	ended := func(dataset *DatasetView) bool {
		status := DatasetStatusOf(dataset.Status)
		return status == DatasetStatusFailed || status == DatasetStatusDeleted
	}
	spec := WaitSpec[*DatasetView]{
		Read: func(ctx context.Context) (*DatasetView, error) { return s.Get(ctx, id) },
		Done: func(dataset *DatasetView) bool {
			if dataset == nil {
				return false
			}
			if o.UntilFunc != nil {
				return o.UntilFunc(dataset)
			}
			status := DatasetStatusOf(dataset.Status)
			for _, target := range until {
				switch {
				case target == DatasetReady && !ended(dataset),
					target == DatasetTerminal && status != DatasetStatusProcessing,
					target == status:
					return true
				}
			}
			return false
		},
		Ended: func(dataset *DatasetView) bool { return dataset != nil && ended(dataset) },
		Status: func(dataset *DatasetView) string {
			if dataset == nil {
				return ""
			}
			return string(DatasetStatusOf(dataset.Status))
		},
		Describe:        "dataset " + id,
		OnUpdate:        o.OnUpdate,
		Subscribe:       s.client.topicChanges(TopicDatasetDetail.Pattern, id),
		PollInterval:    o.PollInterval,
		MaxPollInterval: o.MaxPollInterval,
	}
	return WaitFor(ctx, spec)
}

// completeUploadRequest is the completion of a started upload.
func completeUploadRequest(started *DatasetUploadView, fileName string, size int64) *CompleteDatasetUploadRequest {
	request := &CompleteDatasetUploadRequest{FileName: &fileName, Bytes: &size, PartBytes: &started.PartBytes}
	if started.UploadID != "" {
		request.UploadID = &started.UploadID
	}
	return request
}
