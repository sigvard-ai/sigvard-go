package sigvard

// ScenariosService holds scenarios: the organization's progress through them, and the settings and policy behind it.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type ScenariosService struct {
	client *Client
}

func newScenariosService(c *Client) *ScenariosService {
	return &ScenariosService{client: c}
}
