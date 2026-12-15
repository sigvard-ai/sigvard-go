package sigvard

// EvaluationComparisonsService holds saved comparisons of saves: kept, analysed, followed by their notifications.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EvaluationComparisonsService struct {
	client *Client
}

func newEvaluationComparisonsService(c *Client) *EvaluationComparisonsService {
	return &EvaluationComparisonsService{client: c}
}
