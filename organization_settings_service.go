package sigvard

// OrganizationSettingsService holds settings: the host policy, the hub token, notifications and browser push.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type OrganizationSettingsService struct {
	client *Client
}

func newOrganizationSettingsService(c *Client) *OrganizationSettingsService {
	return &OrganizationSettingsService{client: c}
}
