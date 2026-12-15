package sigvard

// CheckpointsService holds a run's saves: list, pin, pick, download, add to Models, export to other formats, push to
// the Hub, try out. Scopes runs:read, runs:draft and exports:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type CheckpointsService struct {
	client *Client
	// Exports: A save's exports to other formats: quote, start, follow, cancel, download. Scope exports:write.
	Exports *CheckpointExportsService
	// Hub: Pushes of a run's saves to a Hugging Face repository, with the caller's write token, which is used for the
	// push only. Scope exports:write.
	Hub *CheckpointHubService
	// Tryouts: Try-outs: a save answers a few prompts on a briefly rented machine. Scope exports:write.
	Tryouts *CheckpointTryoutsService
}

func newCheckpointsService(c *Client) *CheckpointsService {
	return &CheckpointsService{client: c, Exports: newCheckpointExportsService(c), Hub: newCheckpointHubService(c), Tryouts: newCheckpointTryoutsService(c)}
}
