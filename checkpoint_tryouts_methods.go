package sigvard

import "context"

// The methods of client.Checkpoints.Tryouts, the Go form of the TypeScript SDK's
// CheckpointTryoutsResource: a save answers a few prompts on a briefly rented machine. Scope exports:write.

// tryoutTerminal holds the statuses a try-out ends in.
var tryoutTerminal = []string{"completed", "failed", "stopped"}

// Quote answers what a try-out of the save costs at most on an offer (empty: the cheapest card that runs it).
func (s *CheckpointTryoutsService) Quote(ctx context.Context, runID, save, offerID string, opts ...RequestOption) (*ModelExportQuoteView, error) {
	params := GetCheckpointTryoutQuoteParams{RunID: runID, Name: save}
	if offerID != "" {
		params.OfferID = &offerID
	}
	return s.client.Raw.GetCheckpointTryoutQuote(ctx, params, opts...)
}

// Start starts a try-out. This rents a machine and spends money, at most its CostLimitUsd (read Quote first), on the
// offer named, or the cheapest card that runs it when none is. A call without prompts is refused before anything is
// sent. It is not repeated on a lost answer: read List before trying again.
func (s *CheckpointTryoutsService) Start(ctx context.Context, runID, save string, params StartTryoutParams, opts ...RequestOption) (*CheckpointTryoutView, error) {
	if len(params.Prompts) == 0 {
		return nil, invalidFor("TryCheckpoint", "Give prompts: a call that spends money names it.")
	}
	body := &TryCheckpointRequest{Prompts: params.Prompts}
	if params.OfferID != "" {
		body.OfferID = &params.OfferID
	}
	return s.client.Raw.TryCheckpoint(ctx, TryCheckpointParams{RunID: runID, Name: save, Body: body}, opts...)
}

// Cancel stops a try-out and gives its machine back.
func (s *CheckpointTryoutsService) Cancel(ctx context.Context, runID, save, tryoutID string, opts ...RequestOption) (*CheckpointTryoutView, error) {
	return s.client.Raw.CancelCheckpointTryout(ctx, CancelCheckpointTryoutParams{RunID: runID, Name: save, TryoutID: tryoutID}, opts...)
}

// List answers the run's try-outs.
func (s *CheckpointTryoutsService) List(ctx context.Context, runID string, opts ...RequestOption) (*CheckpointTryoutsView, error) {
	return s.client.Raw.ListCheckpointTryouts(ctx, ListCheckpointTryoutsParams{RunID: runID}, opts...)
}

// WaitFor waits until a try-out is completed (or what options.Until names) and answers it with its answers; it polls.
// A failed or stopped try-out answers an *UnexpectedStatusError carrying it. options may be nil.
func (s *CheckpointTryoutsService) WaitFor(ctx context.Context, runID, tryoutID string, options *TryoutWaitOptions) (*CheckpointTryoutView, error) {
	var o TryoutWaitOptions
	if options != nil {
		o = *options
	}
	job := statusWait[*CheckpointTryoutView]{
		read: func(ctx context.Context) (*CheckpointTryoutView, error) {
			list, err := s.List(ctx, runID)
			if err != nil {
				return nil, err
			}
			if list != nil {
				for i := range list.Tryouts {
					if list.Tryouts[i].ID == tryoutID {
						return &list.Tryouts[i], nil
					}
				}
			}
			return nil, &NotFoundError{&ErrorInfo{Message: "No try-out " + tryoutID + " of run " + runID + ".",
				OperationID: "ListCheckpointTryouts"}}
		},
		status:   func(tryout *CheckpointTryoutView) string { return tryout.Status },
		terminal: tryoutTerminal,
		describe: "try-out " + tryoutID,
	}
	return waitForStatus(ctx, job, o.Until, o.UntilFunc, []string{"completed"}, o.OnUpdate, o.PollInterval, o.MaxPollInterval)
}
