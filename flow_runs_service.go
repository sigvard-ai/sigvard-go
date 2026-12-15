package sigvard

// FlowRunsService holds a flow's runs: follow, pause, resume, cancel, wait.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type FlowRunsService struct {
	client *Client
}

func newFlowRunsService(c *Client) *FlowRunsService {
	return &FlowRunsService{client: c}
}
