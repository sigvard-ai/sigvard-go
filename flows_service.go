package sigvard

// FlowsService holds flows: pipelines the platform runs, so they outlive the program, wait for a person, or run on a
// schedule. Scopes flows:read and flows:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type FlowsService struct {
	client *Client
	// Runs: A flow's runs: follow, pause, resume, cancel, wait.
	Runs *FlowRunsService
	// Triggers: A flow's triggers: a schedule, or a dataset's new revision, that launches it.
	Triggers *FlowTriggersService
	// Templates: Flow templates: built-in and the organization's, a proposal from a goal, a flow saved as a template.
	Templates *FlowTemplatesService
	// Reviews: The reviews a flow's stages wait for; a person gives them, a program reads them.
	Reviews *FlowReviewsService
}

func newFlowsService(c *Client) *FlowsService {
	return &FlowsService{client: c, Runs: newFlowRunsService(c), Triggers: newFlowTriggersService(c), Templates: newFlowTemplatesService(c), Reviews: newFlowReviewsService(c)}
}
