package sigvard

// EvaluationScoringsService holds scorings of saves with functions over a dataset's rows, run on a rented machine:
// List, Quote (nothing is rented yet), Confirm at the price the caller accepts, Get, Cancel and WaitFor.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EvaluationScoringsService struct {
	client *Client
}

func newEvaluationScoringsService(c *Client) *EvaluationScoringsService {
	return &EvaluationScoringsService{client: c}
}
