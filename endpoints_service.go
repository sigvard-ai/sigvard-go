package sigvard

// EndpointsService holds endpoints: create, start, follow, change, stop and delete; starting one rents a machine and
// spends money.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EndpointsService struct {
	client *Client
}

func newEndpointsService(c *Client) *EndpointsService {
	return &EndpointsService{client: c}
}
