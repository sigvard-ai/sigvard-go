package sigvard

import "context"

// The methods of client.Evaluation.Comparisons, the Go form of the TypeScript SDK's
// EvaluationComparisonsResource: saved comparisons of saves, kept, analysed, followed by their notifications.

// List answers the saved comparisons, or a run's when runID is not empty, as a pager read by page number
// from 1: All(ctx) is every comparison as the loop reads it, Page(ctx, &n) page n.
func (s *EvaluationComparisonsService) List(runID string, opts ...RequestOption) *Pager[SavedComparisonSummaryView, int] {
	first := 1
	return NewPager(func(ctx context.Context, page *int) (Page[SavedComparisonSummaryView, int], error) {
		number := first
		if page != nil {
			number = *page
		}
		params := ListSavedComparisonsParams{Page: &number}
		if runID != "" {
			params.RunID = &runID
		}
		answer, err := s.client.Raw.ListSavedComparisons(ctx, params, opts...)
		if err != nil || answer == nil {
			return Page[SavedComparisonSummaryView, int]{}, err
		}
		result := Page[SavedComparisonSummaryView, int]{Items: answer.Items}
		if answer.HasMore {
			next := number + 1
			result.Next = &next
		}
		return result, nil
	}, &first)
}

// Save saves a comparison of saves.
func (s *EvaluationComparisonsService) Save(ctx context.Context, request SaveComparisonRequest, opts ...RequestOption) (*SavedComparisonSummaryView, error) {
	return s.client.Raw.SaveComparison(ctx, SaveComparisonParams{Body: &request}, opts...)
}

// Get answers one saved comparison with its results.
func (s *EvaluationComparisonsService) Get(ctx context.Context, id string, opts ...RequestOption) (*SavedComparisonView, error) {
	return s.client.Raw.GetSavedComparison(ctx, GetSavedComparisonParams{ID: id}, opts...)
}

// Analyze queues the comparison's analysis; Get reads it once ready (comparison:{id}:detail pushes it).
func (s *EvaluationComparisonsService) Analyze(ctx context.Context, id string, opts ...RequestOption) (*PreparedComparisonStateView, error) {
	return s.client.Raw.QueueSavedComparisonAnalysis(ctx, QueueSavedComparisonAnalysisParams{ID: id}, opts...)
}

// MarkRead marks one of the comparison's notifications read.
func (s *EvaluationComparisonsService) MarkRead(ctx context.Context, id, key string, opts ...RequestOption) error {
	return s.client.Raw.MarkComparisonNotificationRead(ctx, MarkComparisonNotificationReadParams{ID: id, Key: key}, opts...)
}

// MarkAllRead marks all of the comparison's notifications read.
func (s *EvaluationComparisonsService) MarkAllRead(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.Raw.MarkAllComparisonNotificationsRead(ctx, MarkAllComparisonNotificationsReadParams{ID: id}, opts...)
}
