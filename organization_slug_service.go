package sigvard

// OrganizationSlugService holds the organization's slug: whether one is free, and changing it.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type OrganizationSlugService struct {
	client *Client
}

func newOrganizationSlugService(c *Client) *OrganizationSlugService {
	return &OrganizationSlugService{client: c}
}
