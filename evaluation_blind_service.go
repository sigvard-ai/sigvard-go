package sigvard

// EvaluationBlindService holds a run's blind review: pairs of answers rated without knowing which save wrote which.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EvaluationBlindService struct {
	client *Client
}

func newEvaluationBlindService(c *Client) *EvaluationBlindService {
	return &EvaluationBlindService{client: c}
}
