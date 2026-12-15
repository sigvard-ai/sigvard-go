package sigvard

// CheckpointTryoutsService holds try-outs: a save answers a few prompts on a briefly rented machine. Scope
// exports:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type CheckpointTryoutsService struct {
	client *Client
}

func newCheckpointTryoutsService(c *Client) *CheckpointTryoutsService {
	return &CheckpointTryoutsService{client: c}
}
