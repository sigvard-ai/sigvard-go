package sigvard

// RunConfigurationsService holds run settings saved under a name, to start a draft from.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type RunConfigurationsService struct {
	client *Client
}

func newRunConfigurationsService(c *Client) *RunConfigurationsService {
	return &RunConfigurationsService{client: c}
}
