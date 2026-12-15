package sigvard

// OrganizationService holds the organization: itself, its people, invitations, positions and settings. Reading needs
// org:read; every change needs the owner-only org:admin.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type OrganizationService struct {
	client *Client
	// Slug: The organization's slug: whether one is free, and changing it.
	Slug *OrganizationSlugService
	// Invitations: Invitations: the open ones, inviting a person, revoking an invitation.
	Invitations *OrganizationInvitationsService
	// Members: Members: the list, removing one, and giving one positions.
	Members *OrganizationMembersService
	// Positions: Positions: named sets of operations a member may do.
	Positions *OrganizationPositionsService
	// Settings: Settings: the host policy, the hub token, notifications and browser push.
	Settings *OrganizationSettingsService
}

func newOrganizationService(c *Client) *OrganizationService {
	return &OrganizationService{client: c, Slug: newOrganizationSlugService(c), Invitations: newOrganizationInvitationsService(c), Members: newOrganizationMembersService(c), Positions: newOrganizationPositionsService(c), Settings: newOrganizationSettingsService(c)}
}
