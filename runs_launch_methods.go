package sigvard

import "context"

// Launch launches a draft (its ID, RunDraftView.ID) on the offer the caller picked (Planner.Offers). It rents a machine
// and spends money, up to params.SpendCapUsd and for at most params.MaxDurationMinutes, both required with
// params.OfferID: a call without one of them is refused before anything is sent. Given params.DraftStamp (the draft's
// Stamp as read), the launch is refused when the draft changed meanwhile. It carries an Idempotency-Key
// (WithIdempotencyKey's, or one generated) sent the same on every retry and answered in LaunchedRun: sent again with the
// same key and body, nothing is rented twice. Follow the run with WaitFor.
func (s *RunsService) Launch(ctx context.Context, draftID string, params LaunchParams, opts ...RequestOption) (*LaunchedRun, error) {
	if err := runRequireLimits("QueueRun", []string{"offerId", "spendCapUsd", "maxDurationMinutes"},
		params.OfferID != "", params.SpendCapUsd != 0, params.MaxDurationMinutes != 0); err != nil {
		return nil, err
	}
	body := params.Queue
	body.OfferID = Ptr(params.OfferID)
	body.SpendCapUsd = Ptr(params.SpendCapUsd)
	body.MaxDurationMinutes = Ptr(params.MaxDurationMinutes)
	body.DraftStamp = nil
	if params.DraftStamp != "" {
		body.DraftStamp = Ptr(params.DraftStamp)
	}
	key, opts := runIdempotencyKey(opts)
	if err := s.client.Raw.QueueRun(ctx, QueueRunParams{ID: draftID, Body: &body}, opts...); err != nil {
		return nil, err
	}
	return &LaunchedRun{ID: draftID, IdempotencyKey: key}, nil
}

// Relaunch relaunches a failed or stopped run from its last uploaded save on a newly rented machine. It spends money:
// the run's limits still count the whole run, so params.SpendCapUsd is the most the run may cost in all (what it spent
// before included) and params.MaxDurationMinutes its whole time limit (the time it already ran included, with at least
// 10 more minutes left), both required. It carries an Idempotency-Key as Launch does.
func (s *RunsService) Relaunch(ctx context.Context, runID string, params RelaunchParams, opts ...RequestOption) (*LaunchedRun, error) {
	if err := runRequireLimits("RelaunchRun", []string{"spendCapUsd", "maxDurationMinutes"},
		params.SpendCapUsd != 0, params.MaxDurationMinutes != 0); err != nil {
		return nil, err
	}
	body := params.Relaunch
	body.SpendCapUsd = Ptr(params.SpendCapUsd)
	body.MaxDurationMinutes = Ptr(params.MaxDurationMinutes)
	key, opts := runIdempotencyKey(opts)
	if err := s.client.Raw.RelaunchRun(ctx, RelaunchRunParams{ID: runID, Body: &body}, opts...); err != nil {
		return nil, err
	}
	return &LaunchedRun{ID: runID, IdempotencyKey: key}, nil
}

// runIdempotencyKey answers the Idempotency-Key a launch is sent with (the one opts name, or a new one) and the options
// that carry it, so the caller learns the key the transport sends on every retry.
func runIdempotencyKey(opts []RequestOption) (string, []RequestOption) {
	if key := newRequestConfig(opts).idempotencyKey; key != "" {
		return key, opts
	}
	key := newIdempotencyKey()
	return key, append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
}
