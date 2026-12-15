package sigvard

import (
	"context"
	"sync"
)

// The methods of client.Planner.Requirements: what a model needs to train on a dataset
// with given settings, measured on the data; a draft adopts them before its launch (Runs.Draft.AdoptRequirements).
// Scope runs:read.

// requirementsTerminal holds the statuses requirements end in.
var requirementsTerminal = []string{string(RequirementsStatusReady), string(RequirementsStatusFailed)}

// Request asks for the requirements of a model (the organization's model id, Models.Get(repoID).ID) on a dataset with
// the given settings, and answers them at once, Waiting until measured. Asked again with the same input, the same
// requirements answer. Follow them with WaitFor.
func (s *PlannerRequirementsService) Request(ctx context.Context, datasetID, modelID string, ask AskRequirementsParams, opts ...RequestOption) (*RequirementViewModel, error) {
	var out RequirementViewModel
	args := &RequestArgs{Path: map[string]any{"datasetId": datasetID, "modelId": modelID}, Body: ask}
	if err := s.client.do(ctx, "AskDatasetRequirements", args, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get answers the requirements as they are now.
func (s *PlannerRequirementsService) Get(ctx context.Context, requirementsID string, opts ...RequestOption) (*RequirementViewModel, error) {
	return s.client.Raw.GetDatasetRequirements(ctx, GetDatasetRequirementsParams{RequirementsID: requirementsID}, opts...)
}

// WaitFor waits until the requirements are Ready (or what options.Until names) and answers them. Once its first read
// names their dataset, model and input, it follows their live topic (requirements:{org}:{dataset}:{model}:{inputSha256})
// and reads them again on every push; without the topic it reads them at options.MaxPollInterval. Requirements that
// end Failed answer an *UnexpectedStatusError carrying them. The deadline is the context's.
func (s *PlannerRequirementsService) WaitFor(ctx context.Context, requirementsID string, options *RequirementsWaitOptions) (*RequirementViewModel, error) {
	var (
		mu        sync.Mutex
		followCtx context.Context
		changed   func()
		stop      func()
	)
	subscribe := func(ctx context.Context, onChange func()) (func(), error) {
		mu.Lock()
		followCtx, changed = ctx, onChange
		mu.Unlock()
		return func() {
			mu.Lock()
			defer mu.Unlock()
			if stop != nil {
				stop()
			}
		}, nil
	}
	read := func(ctx context.Context) (*RequirementViewModel, error) {
		view, err := s.Get(ctx, requirementsID)
		if err != nil || view == nil || view.InputSha256 == "" {
			return view, err
		}
		mu.Lock()
		defer mu.Unlock()
		if stop == nil && followCtx != nil {
			stop, _ = s.client.topicChanges(TopicRequirements.Pattern, view.DatasetID, view.ModelID, view.InputSha256)(followCtx, changed)
		}
		return view, nil
	}
	spec := runJobSpec[*RequirementViewModel]{
		read: read,
		status: func(view *RequirementViewModel) string {
			if view == nil {
				return ""
			}
			return string(view.Status)
		},
		terminal:  requirementsTerminal,
		describe:  "requirements " + requirementsID,
		subscribe: subscribe,
		fallback:  string(RequirementsStatusReady),
	}
	if options != nil {
		spec.until = runStatusTexts(options.Until)
		spec.untilFunc = options.UntilFunc
		spec.onUpdate = options.OnUpdate
		spec.pollInterval = options.PollInterval
		spec.maxPollInterval = options.MaxPollInterval
	}
	return runJobWait(ctx, spec)
}
