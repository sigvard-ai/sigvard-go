package sigvard

// OrganizationMembersService holds members: the list, removing one, and giving one positions.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type OrganizationMembersService struct {
	client *Client
}

func newOrganizationMembersService(c *Client) *OrganizationMembersService {
	return &OrganizationMembersService{client: c}
}
