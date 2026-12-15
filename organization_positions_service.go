package sigvard

// OrganizationPositionsService holds positions: named sets of operations a member may do.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type OrganizationPositionsService struct {
	client *Client
}

func newOrganizationPositionsService(c *Client) *OrganizationPositionsService {
	return &OrganizationPositionsService{client: c}
}
