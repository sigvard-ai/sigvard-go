package sigvard

// CheckpointExportsService holds a save's exports to other formats: quote, start, follow, cancel, download. Scope
// exports:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type CheckpointExportsService struct {
	client *Client
}

func newCheckpointExportsService(c *Client) *CheckpointExportsService {
	return &CheckpointExportsService{client: c}
}
