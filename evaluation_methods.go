package sigvard

import (
	"context"
	"io"
)

// The methods of client.Evaluation, the Go form of the TypeScript SDK's EvaluationResource: a
// run's answers and their ratings, comparisons of runs and saves, the proof report. Scopes runs:read, runs:draft and
// exports:write (compared exports).

// Answers answers the run's answers to its control prompts, save by save, with their ratings.
func (s *EvaluationService) Answers(ctx context.Context, runID string, opts ...RequestOption) (*AnswerReviewView, error) {
	return s.client.Raw.GetRunAnswers(ctx, GetRunAnswersParams{ID: runID}, opts...)
}

// RateAnswer rates one of the run's answers.
func (s *EvaluationService) RateAnswer(ctx context.Context, runID string, rating RateAnswerRequest, opts ...RequestOption) error {
	return s.client.Raw.RateRunAnswer(ctx, RateRunAnswerParams{ID: runID, Body: &rating}, opts...)
}

// Compare compares runs: their settings, metrics and results side by side.
func (s *EvaluationService) Compare(ctx context.Context, runIDs []string, opts ...RequestOption) (*ComparisonView, error) {
	return s.client.Raw.CompareRuns(ctx, CompareRunsParams{RunIDs: runIDs}, opts...)
}

// CompareSaves compares saves of one or more runs, function by function, with the request in the body.
func (s *EvaluationService) CompareSaves(ctx context.Context, request CompareSavesRequest, opts ...RequestOption) (*SaveComparisonView, error) {
	return s.client.Raw.CompareSavesByBody(ctx, CompareSavesByBodyParams{Body: &request}, opts...)
}

// CompareSavesByQuery asks the same comparison of saves by its address (as the portal's links carry it).
func (s *EvaluationService) CompareSavesByQuery(ctx context.Context, query CompareSavesParams, opts ...RequestOption) (*SaveComparisonView, error) {
	return s.client.Raw.CompareSaves(ctx, query, opts...)
}

// ComparedManifests answers the export manifests of compared runs. Scope exports:write.
func (s *EvaluationService) ComparedManifests(ctx context.Context, runIDs []string, opts ...RequestOption) ([]RunExportManifestView, error) {
	return s.client.Raw.GetComparedExportManifests(ctx, GetComparedExportManifestsParams{RunIDs: runIDs}, opts...)
}

// ComparedMetrics opens the compared runs' metrics as one CSV file, layout "long" or "wide" (empty: the platform's
// default), as an io.ReadCloser the caller closes. Scope exports:write.
func (s *EvaluationService) ComparedMetrics(ctx context.Context, runIDs []string, layout string, opts ...RequestOption) (io.ReadCloser, error) {
	args := &RequestArgs{Query: map[string]any{"run_ids": runIDs}}
	if layout != "" {
		args.Query["layout"] = layout
	}
	var file io.ReadCloser
	if err := s.client.do(ctx, "ExportComparedMetrics", args, &file, answerAsFile(opts)); err != nil {
		return nil, err
	}
	return file, nil
}

// Proof answers the run's proof report: what it set out to show and what it showed.
func (s *EvaluationService) Proof(ctx context.Context, runID string, opts ...RequestOption) (*TrainingProofReportResponse, error) {
	return s.client.Raw.GetRunProofReport(ctx, GetRunProofReportParams{ID: runID}, opts...)
}

// ProofFile opens the run's proof report as a file, format "json" or "pdf", as an io.ReadCloser the caller closes.
func (s *EvaluationService) ProofFile(ctx context.Context, runID, format string, opts ...RequestOption) (io.ReadCloser, error) {
	var file io.ReadCloser
	args := &RequestArgs{Path: map[string]any{"id": runID, "format": format}}
	if err := s.client.do(ctx, "DownloadRunProofReport", args, &file, answerAsFile(opts)); err != nil {
		return nil, err
	}
	return file, nil
}

// ProofEvidence answers the evidence behind the run's proof, function by function, page by page; query may be nil.
func (s *EvaluationService) ProofEvidence(ctx context.Context, runID string, query *ProofEvidenceQuery, opts ...RequestOption) (*RunProofEvidenceView, error) {
	params := GetRunProofEvidenceParams{ID: runID}
	if query != nil {
		params.Function, params.Order, params.Page = query.Function, query.Order, query.Page
	}
	return s.client.Raw.GetRunProofEvidence(ctx, params, opts...)
}
