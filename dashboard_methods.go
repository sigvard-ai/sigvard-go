package sigvard

import "context"

// The methods of client.Dashboard, the Go form of the TypeScript SDK's DashboardResource.

// Get answers the dashboard for a period, a person or a model (params may be nil).
func (s *DashboardService) Get(ctx context.Context, params *GetDashboardParams, opts ...RequestOption) (*DashboardView, error) {
	var p GetDashboardParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.GetDashboard(ctx, p, opts...)
}

// Runs answers the runs behind one figure of the dashboard (needs runs:read; params may be nil).
func (s *DashboardService) Runs(ctx context.Context, params *GetDashboardRunSetParams, opts ...RequestOption) (*RunSetView, error) {
	var p GetDashboardRunSetParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.GetDashboardRunSet(ctx, p, opts...)
}
