package sigvard

// FlowTriggersService holds a flow's triggers: a schedule, or a dataset's new revision, that launches it.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type FlowTriggersService struct {
	client *Client
}

func newFlowTriggersService(c *Client) *FlowTriggersService {
	return &FlowTriggersService{client: c}
}
