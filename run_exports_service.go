package sigvard

// RunExportsService holds a run's data out of the platform: the manifest, the metrics file and the experiment
// trackers. Scope exports:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type RunExportsService struct {
	client *Client
}

func newRunExportsService(c *Client) *RunExportsService {
	return &RunExportsService{client: c}
}
