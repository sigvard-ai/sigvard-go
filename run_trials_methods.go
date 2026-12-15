package sigvard

import "context"

// The methods of client.Runs.Trials: a short paid start on a card before the whole run.

// Quote answers what a trial run on an offer (query.OfferID) costs.
func (s *RunTrialsService) Quote(ctx context.Context, query GetTrialRunQuoteParams, opts ...RequestOption) (*TrialRunQuoteView, error) {
	return s.client.Raw.GetTrialRunQuote(ctx, query, opts...)
}

// Continue goes on from a passed trial run to the whole run. It spends money, up to limits.SpendCapUsd, which is
// required: a call without it is refused before anything is sent.
func (s *RunTrialsService) Continue(ctx context.Context, runID string, limits ContinueTrialParams, opts ...RequestOption) error {
	if err := runRequireLimits("ContinueTrialRun", []string{"spendCapUsd"}, limits.SpendCapUsd != 0); err != nil {
		return err
	}
	body := ContinueTrialRunRequest{SpendCapUsd: Ptr(limits.SpendCapUsd)}
	return s.client.Raw.ContinueTrialRun(ctx, ContinueTrialRunParams{ID: runID, Body: &body}, opts...)
}
