package sigvard

import "context"

// The methods of client.Flows.Reviews, the Go form of the TypeScript SDK's FlowReviewsResource:
// the review stages that wait for a person, read here. The rating stays a person's, in the portal (or by
// client.Raw.RateFlowReviewItem for a program a person drives).

// Mine answers the reviews waiting for the caller.
func (s *FlowReviewsService) Mine(ctx context.Context, opts ...RequestOption) ([]FlowReviewMineView, error) {
	return s.client.Raw.ListMyFlowReviews(ctx, opts...)
}

// Get answers one review with its tally.
func (s *FlowReviewsService) Get(ctx context.Context, reviewID string, opts ...RequestOption) (*FlowStageReviewView, error) {
	return s.client.Raw.GetFlowReview(ctx, GetFlowReviewParams{ReviewID: reviewID}, opts...)
}

// Next answers the next item of a review for the caller, or nil when nothing is left for them or the review closed
// (the API answers 204). Scope flows:write.
func (s *FlowReviewsService) Next(ctx context.Context, reviewID string, opts ...RequestOption) (*FlowReviewItemView, error) {
	return s.client.Raw.GetNextFlowReviewItem(ctx, GetNextFlowReviewItemParams{ReviewID: reviewID}, opts...)
}
