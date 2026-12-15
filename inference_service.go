package sigvard

// InferenceService holds inference endpoints, their keys, telemetry and benchmarks, and calls to an endpoint with its
// own key. Scopes inference:read, inference:deploy and inference:keys.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type InferenceService struct {
	client *Client
	// Endpoints: Endpoints: create, start, follow, change, stop and delete; starting one rents a machine and spends
	// money.
	Endpoints *EndpointsService
	// Keys: An endpoint's keys.
	Keys *EndpointKeysService
	// Benchmarks: An endpoint's serving benchmarks.
	Benchmarks *BenchmarksService
}

func newInferenceService(c *Client) *InferenceService {
	return &InferenceService{client: c, Endpoints: newEndpointsService(c), Keys: newEndpointKeysService(c), Benchmarks: newBenchmarksService(c)}
}
