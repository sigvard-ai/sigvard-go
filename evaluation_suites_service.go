package sigvard

// EvaluationSuitesService holds the organization's evaluation suites, which flows' evaluation stages and scorings run.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EvaluationSuitesService struct {
	client *Client
}

func newEvaluationSuitesService(c *Client) *EvaluationSuitesService {
	return &EvaluationSuitesService{client: c}
}
