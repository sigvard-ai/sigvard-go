package sigvard

// FunctionsService holds custom loss and reward functions: list, search, create, version, check, delete. Scopes
// functions:read and functions:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type FunctionsService struct {
	client *Client
}

func newFunctionsService(c *Client) *FunctionsService {
	return &FunctionsService{client: c}
}
