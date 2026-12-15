package sigvard

import "context"

// The methods of client.Planner.History: what earlier runs of the organization teach a plan.

// GoalOutcomes answers what runs of these models (query.HfRepoID) reached on an objective.
func (s *PlannerHistoryService) GoalOutcomes(ctx context.Context, query ListGoalOutcomesParams, opts ...RequestOption) ([]GoalOutcomeView, error) {
	return s.client.Raw.ListGoalOutcomes(ctx, query, opts...)
}

// GoalRuns answers the runs of a model on an objective.
func (s *PlannerHistoryService) GoalRuns(ctx context.Context, query ListGoalRunsParams, opts ...RequestOption) ([]GoalRunView, error) {
	return s.client.Raw.ListGoalRuns(ctx, query, opts...)
}

// Gradients answers the gradients earlier runs of a model saw, by objective and method.
func (s *PlannerHistoryService) Gradients(ctx context.Context, query ListGradientHistoryParams, opts ...RequestOption) ([]GradientHistoryView, error) {
	return s.client.Raw.ListGradientHistory(ctx, query, opts...)
}

// ProfileGains answers what each training profile gained on a model.
func (s *PlannerHistoryService) ProfileGains(ctx context.Context, hfRepoID string, opts ...RequestOption) ([]ProfileGainView, error) {
	return s.client.Raw.ListProfileGains(ctx, ListProfileGainsParams{HfRepoID: hfRepoID}, opts...)
}
