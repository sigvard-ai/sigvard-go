package sigvard

import "context"

// The methods of client.Flows.Templates, the Go form of the TypeScript SDK's
// FlowTemplatesResource: built-in templates and the organization's, a proposal from a goal, a flow saved as a template.

// List answers the templates.
func (s *FlowTemplatesService) List(ctx context.Context, opts ...RequestOption) ([]FlowTemplateView, error) {
	return s.client.Raw.ListFlowTemplates(ctx, opts...)
}

// Propose proposes a flow for a goal and the caller's data.
func (s *FlowTemplatesService) Propose(ctx context.Context, request FlowProposalRequest, opts ...RequestOption) (*FlowProposalView, error) {
	return s.client.Raw.ProposeFlow(ctx, ProposeFlowParams{Body: &request}, opts...)
}

// Save saves a flow as a template.
func (s *FlowTemplatesService) Save(ctx context.Context, flowID string, request FlowTemplateRequest, opts ...RequestOption) (*FlowTemplateView, error) {
	return s.client.Raw.SaveFlowTemplate(ctx, SaveFlowTemplateParams{ID: flowID, Body: &request}, opts...)
}

// Delete deletes one of the organization's templates.
func (s *FlowTemplatesService) Delete(ctx context.Context, templateID string, opts ...RequestOption) error {
	return s.client.Raw.DeleteFlowTemplate(ctx, DeleteFlowTemplateParams{TemplateID: templateID}, opts...)
}
