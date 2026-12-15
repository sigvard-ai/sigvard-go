package sigvard

import "context"

// The methods of client.Sweeps, the Go form of the TypeScript SDK's SweepsResource: trials over a
// run's settings, within a cap the caller names. Start spends money: its trials rent machines until the sweep's CapUsd
// or its deadline. Scopes runs:read, runs:draft, runs:launch and runs:stop.

var (
	// sweepTerminal holds the statuses a sweep ends in.
	sweepTerminal = []string{"completed", "cap_reached", "deadline_reached", "stopped", "failed"}
	// sweepNormalEnds holds the ends a wait answers by default.
	sweepNormalEnds = []string{"completed", "cap_reached", "deadline_reached"}
)

// List answers the organization's sweeps.
func (s *SweepsService) List(ctx context.Context, opts ...RequestOption) ([]SweepView, error) {
	return s.client.Raw.ListSweeps(ctx, opts...)
}

// Get answers one sweep with its trials.
func (s *SweepsService) Get(ctx context.Context, id string, opts ...RequestOption) (*SweepView, error) {
	return s.client.Raw.GetSweep(ctx, GetSweepParams{ID: id}, opts...)
}

// Create creates a sweep over a run's settings, with its cap and its deadline (both named; a call without either is
// refused before anything is sent); nothing is rented until Start.
func (s *SweepsService) Create(ctx context.Context, input CreateSweepInput, opts ...RequestOption) (*SweepView, error) {
	var missing []string
	if input.BaseRunID == "" {
		missing = append(missing, "baseRunId")
	}
	if input.CapUsd == nil {
		missing = append(missing, "capUsd")
	}
	if len(missing) > 0 {
		return nil, invalidFor("CreateSweep", "Give "+joinNames(missing)+": a call that spends money names it.")
	}
	if input.DeadlineHours == nil && !input.NoDeadline {
		return nil, invalidFor("CreateSweep", "Give deadlineHours: a number, or NoDeadline for no deadline.")
	}
	if input.DeadlineHours != nil && input.NoDeadline {
		return nil, invalidFor("CreateSweep", "Give deadlineHours or NoDeadline, not both.")
	}
	body := struct {
		CreateSweepRequest
		// DeadlineHours shadows the request's own field so that no deadline travels as null, said explicitly.
		DeadlineHours *float64 `json:"deadlineHours"`
	}{
		CreateSweepRequest: CreateSweepRequest{BaseRunID: &input.BaseRunID, Name: input.Name, Strategy: input.Strategy,
			Dimensions: input.Dimensions, Seed: input.Seed, Trials: input.Trials, Objective: input.Objective,
			Pruning: input.Pruning, CapUsd: input.CapUsd, Concurrency: input.Concurrency},
		DeadlineHours: input.DeadlineHours,
	}
	var out *SweepView
	if err := s.client.do(ctx, "CreateSweep", &RequestArgs{Body: body}, &out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// Forecast answers what the sweep would cost and take on a card (nil: the platform's): its trials, time and money, in
// scenarios.
func (s *SweepsService) Forecast(ctx context.Context, id string, card *SweepCard, opts ...RequestOption) (*SweepForecastView, error) {
	return s.client.Raw.ForecastSweep(ctx, ForecastSweepParams{ID: id, Body: &ForecastSweepRequest{Card: card}}, opts...)
}

// Start starts the sweep on the card the caller picked (request.Card, required; a call without it is refused before
// anything is sent). This spends money: its trials rent machines until the sweep's CapUsd is committed or its
// deadline passes. It is not repeated on a lost answer: read Get before trying again.
func (s *SweepsService) Start(ctx context.Context, id string, request StartSweepRequest, opts ...RequestOption) (*SweepView, error) {
	if request.Card == nil {
		return nil, invalidFor("StartSweep", "Give card: a call that spends money names it.")
	}
	return s.client.Raw.StartSweep(ctx, StartSweepParams{ID: id, Body: &StartSweepRequest{Card: request.Card}}, opts...)
}

// Stop stops the sweep: no new trial starts, the running ones are stopped.
func (s *SweepsService) Stop(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.Raw.StopSweep(ctx, StopSweepParams{ID: id}, opts...)
}

// WaitFor waits until the sweep ends normally (completed, cap_reached, deadline_reached; or what options.Until names),
// following sweep:{id}:detail; stopped or failed answers an *UnexpectedStatusError carrying the sweep. options may be
// nil. Ending the wait never stops the sweep.
func (s *SweepsService) WaitFor(ctx context.Context, id string, options *SweepWaitOptions) (*SweepView, error) {
	var o SweepWaitOptions
	if options != nil {
		o = *options
	}
	job := statusWait[*SweepView]{
		read: func(ctx context.Context) (*SweepView, error) { return s.Get(ctx, id) },
		status: func(sweep *SweepView) string {
			if sweep == nil {
				return ""
			}
			return sweep.Status
		},
		terminal:  sweepTerminal,
		describe:  "sweep " + id,
		subscribe: s.client.topicChanges(TopicSweepDetail.Pattern, id),
	}
	return waitForStatus(ctx, job, o.Until, o.UntilFunc, sweepNormalEnds, o.OnUpdate, o.PollInterval, o.MaxPollInterval)
}
