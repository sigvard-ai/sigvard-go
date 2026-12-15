package sigvard

// PlannerRequirementsService holds requirements of a dataset and a model: ask for them, read them, wait until they are
// ready.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type PlannerRequirementsService struct {
	client *Client
}

func newPlannerRequirementsService(c *Client) *PlannerRequirementsService {
	return &PlannerRequirementsService{client: c}
}
