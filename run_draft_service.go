package sigvard

// RunDraftService holds the person's one run draft, shared with the Tuning wizard and every program holding that
// person's key: read before it is written.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type RunDraftService struct {
	client *Client
}

func newRunDraftService(c *Client) *RunDraftService {
	return &RunDraftService{client: c}
}
