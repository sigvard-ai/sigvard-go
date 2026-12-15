package sigvard

import "context"

// The methods of client.Evaluation.Scorings, the Go form of the TypeScript SDK's
// EvaluationScoringsResource: scorings of saves with functions on a rented machine, quoted first, then confirmed at
// the price the caller accepts. Scopes runs:read and runs:launch.

// scoringTerminal holds the statuses a scoring ends in.
var scoringTerminal = []string{"completed", "released", "failed", "cancelled", "stopped"}

// List answers the scorings, or those of some saves (checkpoints as the API takes them; empty: all).
func (s *EvaluationScoringsService) List(ctx context.Context, checkpoints string, opts ...RequestOption) ([]ComparisonScoringView, error) {
	var params ListComparisonScoringsParams
	if checkpoints != "" {
		params.Checkpoints = &checkpoints
	}
	return s.client.Raw.ListComparisonScorings(ctx, params, opts...)
}

// Quote quotes a scoring: the machine, its price and the most it may cost (MaxGrossUsd). Nothing is rented yet.
func (s *EvaluationScoringsService) Quote(ctx context.Context, request QuoteComparisonScoringRequest, opts ...RequestOption) (*ComparisonScoringView, error) {
	return s.client.Raw.QuoteComparisonScoring(ctx, QuoteComparisonScoringParams{Body: &request}, opts...)
}

// Get answers one scoring as it is now.
func (s *EvaluationScoringsService) Get(ctx context.Context, id string, opts ...RequestOption) (*ComparisonScoringView, error) {
	return s.client.Raw.GetComparisonScoring(ctx, GetComparisonScoringParams{ID: id}, opts...)
}

// Confirm confirms a quoted scoring. This rents a machine and spends money, at most limits.AcceptedGrossUsd (required:
// the quote's MaxGrossUsd the caller accepts); a call without it is refused before anything is sent. It is not
// repeated on a lost answer: read Get before trying again.
func (s *EvaluationScoringsService) Confirm(ctx context.Context, id string, limits ConfirmComparisonScoringRequest, opts ...RequestOption) (*ComparisonScoringView, error) {
	if limits.AcceptedGrossUsd == nil {
		return nil, invalidFor("ConfirmComparisonScoring", "Give acceptedGrossUsd: a call that spends money names it.")
	}
	body := &ConfirmComparisonScoringRequest{AcceptedGrossUsd: limits.AcceptedGrossUsd}
	return s.client.Raw.ConfirmComparisonScoring(ctx, ConfirmComparisonScoringParams{ID: id, Body: body}, opts...)
}

// Cancel cancels a scoring and gives its machine back.
func (s *EvaluationScoringsService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*ComparisonScoringView, error) {
	return s.client.Raw.CancelComparisonScoring(ctx, CancelComparisonScoringParams{ID: id}, opts...)
}

// WaitFor waits until a scoring is completed (or what options.Until names); it polls. A scoring that ends in another
// status answers an *UnexpectedStatusError carrying it. options may be nil. Ending the wait never stops the scoring.
func (s *EvaluationScoringsService) WaitFor(ctx context.Context, id string, options *ScoringWaitOptions) (*ComparisonScoringView, error) {
	var o ScoringWaitOptions
	if options != nil {
		o = *options
	}
	job := statusWait[*ComparisonScoringView]{
		read: func(ctx context.Context) (*ComparisonScoringView, error) { return s.Get(ctx, id) },
		status: func(scoring *ComparisonScoringView) string {
			if scoring == nil {
				return ""
			}
			return scoring.Status
		},
		terminal: scoringTerminal,
		describe: "scoring " + id,
	}
	return waitForStatus(ctx, job, o.Until, o.UntilFunc, []string{"completed"}, o.OnUpdate, o.PollInterval, o.MaxPollInterval)
}
