package sigvard

// PlannerHistoryService holds what earlier runs of the organization teach a plan: outcomes per goal, runs per goal,
// gradients, profile gains.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type PlannerHistoryService struct {
	client *Client
}

func newPlannerHistoryService(c *Client) *PlannerHistoryService {
	return &PlannerHistoryService{client: c}
}
