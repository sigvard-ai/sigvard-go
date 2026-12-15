package sigvard

// SweepsService holds sweeps: trials over a run's settings, within a cap the caller names. Starting one spends money
// until its cap or its deadline. Scopes runs:read, runs:draft, runs:launch and runs:stop.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type SweepsService struct {
	client *Client
}

func newSweepsService(c *Client) *SweepsService {
	return &SweepsService{client: c}
}
