package sigvard

import "context"

// The methods of client.Runs.Draft. A person has one draft, shared with the Tuning
// wizard and every program that holds the person's key, so two programs, or a program and a person, can overwrite each
// other's draft. Every write here names the version it read (baseVersion), so the server refuses it when someone
// changed the draft meanwhile; the launch carries the draft's Stamp the same way (LaunchParams.DraftStamp). Scope
// runs:draft.

// Get answers the caller's draft, opened when there is none.
func (s *RunDraftService) Get(ctx context.Context, opts ...RequestOption) (*RunDraftView, error) {
	return s.client.Raw.OpenRunDraft(ctx, opts...)
}

// Update changes the draft: the dataset, the model, the settings, the start point, the mix. It writes over base (the
// draft as the caller read it) or, when base is nil, over the draft read just before; refused when the draft changed
// meanwhile. The BaseVersion of changes is set from that draft.
func (s *RunDraftService) Update(ctx context.Context, changes EditRunDraftRequest, base *RunDraftView, opts ...RequestOption) (*RunDraftView, error) {
	draft, err := s.base(ctx, base, opts)
	if err != nil {
		return nil, err
	}
	changes.BaseVersion = Ptr(draft.Version)
	return s.client.Raw.EditRunDraft(ctx, EditRunDraftParams{ID: draft.ID, Body: &changes}, opts...)
}

// Clear empties the draft, over base or, when base is nil, the draft read just before.
func (s *RunDraftService) Clear(ctx context.Context, base *RunDraftView, opts ...RequestOption) (*RunDraftView, error) {
	draft, err := s.base(ctx, base, opts)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.ClearRunDraft(ctx, ClearRunDraftParams{ID: draft.ID, Body: &ClearRunDraftRequest{BaseVersion: Ptr(draft.Version)}}, opts...)
}

// AdoptRequirements takes ready requirements (Planner.Requirements) into the draft: their settings and their analysis;
// over base or, when base is nil, the draft read just before.
func (s *RunDraftService) AdoptRequirements(ctx context.Context, requirementsID string, base *RunDraftView, opts ...RequestOption) (*RunDraftView, error) {
	draft, err := s.base(ctx, base, opts)
	if err != nil {
		return nil, err
	}
	body := AdoptRunRequirementsRequest{RequirementsID: Ptr(requirementsID), BaseVersion: Ptr(draft.Version)}
	return s.client.Raw.AdoptRunRequirements(ctx, AdoptRunRequirementsParams{ID: draft.ID, Body: &body}, opts...)
}

// base answers the draft a write goes over: the one given, or the draft read now.
func (s *RunDraftService) base(ctx context.Context, base *RunDraftView, opts []RequestOption) (*RunDraftView, error) {
	if base != nil {
		return base, nil
	}
	return s.Get(ctx, opts...)
}
