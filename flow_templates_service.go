package sigvard

// FlowTemplatesService holds flow templates: built-in and the organization's, a proposal from a goal, a flow saved as
// a template.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type FlowTemplatesService struct {
	client *Client
}

func newFlowTemplatesService(c *Client) *FlowTemplatesService {
	return &FlowTemplatesService{client: c}
}
