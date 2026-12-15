package sigvard

// EndpointKeysService holds an endpoint's keys.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EndpointKeysService struct {
	client *Client
}

func newEndpointKeysService(c *Client) *EndpointKeysService {
	return &EndpointKeysService{client: c}
}
