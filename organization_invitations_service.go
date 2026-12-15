package sigvard

// OrganizationInvitationsService holds invitations: the open ones, inviting a person, revoking an invitation.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type OrganizationInvitationsService struct {
	client *Client
}

func newOrganizationInvitationsService(c *Client) *OrganizationInvitationsService {
	return &OrganizationInvitationsService{client: c}
}
