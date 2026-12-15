package sigvard

// CheckpointHubService holds pushes of a run's saves to a Hugging Face repository, with the caller's write token,
// which is used for the push only. Scope exports:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type CheckpointHubService struct {
	client *Client
}

func newCheckpointHubService(c *Client) *CheckpointHubService {
	return &CheckpointHubService{client: c}
}
