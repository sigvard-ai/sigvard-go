package sigvard

// BenchmarksService holds an endpoint's serving benchmarks.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BenchmarksService struct {
	client *Client
}

func newBenchmarksService(c *Client) *BenchmarksService {
	return &BenchmarksService{client: c}
}
