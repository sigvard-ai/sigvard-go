package sigvard

import "context"

// The methods of client.Evaluation.Blind, the Go form of the TypeScript SDK's
// EvaluationBlindResource: pairs of a run's answers rated without knowing which save wrote which.

// List answers the pairs of answers to rate.
func (s *EvaluationBlindService) List(ctx context.Context, runID string, opts ...RequestOption) ([]BlindAnswerView, error) {
	return s.client.Raw.GetRunBlindAnswers(ctx, GetRunBlindAnswersParams{ID: runID}, opts...)
}

// Rate rates one pair.
func (s *EvaluationBlindService) Rate(ctx context.Context, runID string, rating RateBlindAnswerRequest, opts ...RequestOption) error {
	return s.client.Raw.RateRunBlindAnswer(ctx, RateRunBlindAnswerParams{ID: runID, Body: &rating}, opts...)
}

// Close closes the review and reveals which save wrote which answer.
func (s *EvaluationBlindService) Close(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.CloseRunBlindReview(ctx, CloseRunBlindReviewParams{ID: runID}, opts...)
}
