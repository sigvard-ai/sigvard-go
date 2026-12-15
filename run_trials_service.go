package sigvard

// RunTrialsService holds trial runs: a short paid start on a card before the whole run.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type RunTrialsService struct {
	client *Client
}

func newRunTrialsService(c *Client) *RunTrialsService {
	return &RunTrialsService{client: c}
}
