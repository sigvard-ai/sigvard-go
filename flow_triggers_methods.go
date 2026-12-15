package sigvard

import "context"

// The methods of client.Flows.Triggers, the Go form of the TypeScript SDK's
// FlowTriggersResource: a schedule, or a dataset's new revision, that launches a flow. Scopes flows:read and
// flows:write.

// List answers the flow's triggers.
func (s *FlowTriggersService) List(ctx context.Context, flowID string, opts ...RequestOption) ([]FlowTriggerView, error) {
	return s.client.Raw.ListFlowTriggers(ctx, ListFlowTriggersParams{ID: flowID}, opts...)
}

// Set sets a trigger. Each launch it makes spends money within the flow's budget, so the caller names that budget;
// it is checked against the flow before anything is sent.
func (s *FlowTriggersService) Set(ctx context.Context, flowID string, trigger FlowTriggerRequest, budget FlowBudget, opts ...RequestOption) (*FlowTriggerView, error) {
	what := "A launch of flow " + flowID
	if err := budget.check("SetFlowTrigger", what); err != nil {
		return nil, err
	}
	flow, err := s.client.Raw.GetFlow(ctx, GetFlowParams{ID: flowID}, opts...)
	if err != nil {
		return nil, err
	}
	if err := confirmBudget("SetFlowTrigger", budget, flowBudgetOf(flow), what); err != nil {
		return nil, err
	}
	return s.client.Raw.SetFlowTrigger(ctx, SetFlowTriggerParams{ID: flowID, Body: &trigger}, opts...)
}

// Remove removes a trigger.
func (s *FlowTriggersService) Remove(ctx context.Context, flowID, triggerID string, opts ...RequestOption) error {
	return s.client.Raw.RemoveFlowTrigger(ctx, RemoveFlowTriggerParams{ID: flowID, TriggerID: triggerID}, opts...)
}
