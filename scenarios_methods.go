package sigvard

import "context"

// The methods of client.Scenarios, the Go form of the TypeScript SDK's ScenariosResource.

// List answers the scenarios with the organization's progress in each.
func (s *ScenariosService) List(ctx context.Context, opts ...RequestOption) ([]ScenarioProgressView, error) {
	return s.client.Raw.ListScenarios(ctx, opts...)
}

// Move moves a scenario to a step or state.
func (s *ScenariosService) Move(ctx context.Context, scenario string, body MoveScenarioRequest, opts ...RequestOption) (*ScenarioProgressView, error) {
	return s.client.Raw.MoveScenario(ctx, MoveScenarioParams{Scenario: scenario, Body: &body}, opts...)
}

// TellFunnel records a step of a scenario's funnel.
func (s *ScenariosService) TellFunnel(ctx context.Context, scenario string, body TellScenarioFunnelRequest, opts ...RequestOption) error {
	return s.client.Raw.TellScenarioFunnel(ctx, TellScenarioFunnelParams{Scenario: scenario, Body: &body}, opts...)
}

// Settings answers the scenarios' settings.
func (s *ScenariosService) Settings(ctx context.Context, opts ...RequestOption) ([]ScenarioSettingView, error) {
	return s.client.Raw.ListScenarioSettings(ctx, opts...)
}

// ProgressPolicy answers how progress through scenarios is counted.
func (s *ScenariosService) ProgressPolicy(ctx context.Context, opts ...RequestOption) (*ScenarioProgressPolicyView, error) {
	return s.client.Raw.GetScenarioProgressPolicy(ctx, opts...)
}
