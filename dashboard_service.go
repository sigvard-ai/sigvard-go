package sigvard

// DashboardService holds the organization's dashboard: its figures for a period, and the runs behind one of them.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type DashboardService struct {
	client *Client
}

func newDashboardService(c *Client) *DashboardService {
	return &DashboardService{client: c}
}
