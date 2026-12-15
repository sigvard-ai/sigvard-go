package sigvard

import "context"

// The methods of client.Organization and its parts, the Go form of the TypeScript SDK's
// OrganizationResource. Reading needs org:read; every change needs the owner-only org:admin. Where a method takes an
// organizationID, an empty one names the key's own organization, read from its access token. Webhook settings live in
// client.Webhooks.

// Get answers the organization (the key's own when organizationID is empty).
func (s *OrganizationService) Get(ctx context.Context, organizationID string, opts ...RequestOption) (*OrganizationView, error) {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.GetOrganization(ctx, GetOrganizationParams{ID: id}, opts...)
}

// BySlug answers an organization by its slug.
func (s *OrganizationService) BySlug(ctx context.Context, slug string, opts ...RequestOption) (*OrganizationView, error) {
	return s.client.Raw.GetOrganizationBySlug(ctx, GetOrganizationBySlugParams{Slug: slug}, opts...)
}

// Mine answers the organizations the caller belongs to.
func (s *OrganizationService) Mine(ctx context.Context, opts ...RequestOption) ([]OrganizationView, error) {
	return s.client.Raw.GetMyOrganizations(ctx, opts...)
}

// People answers the people of the organization.
func (s *OrganizationService) People(ctx context.Context, opts ...RequestOption) ([]PersonView, error) {
	return s.client.Raw.GetOrganizationPeople(ctx, opts...)
}

// PlatformStatus answers whether the platform is working for the organization now.
func (s *OrganizationService) PlatformStatus(ctx context.Context, opts ...RequestOption) (*PlatformStatusView, error) {
	return s.client.Raw.GetOrganizationPlatformStatus(ctx, opts...)
}

// Validate answers whether a slug is free and well formed.
func (s *OrganizationSlugService) Validate(ctx context.Context, slug string, opts ...RequestOption) (*OrganizationSlugValidationView, error) {
	return s.client.Raw.ValidateOrganizationSlug(ctx, ValidateOrganizationSlugParams{Slug: slug}, opts...)
}

// Set changes the organization's slug (the key's own organization when organizationID is empty).
func (s *OrganizationSlugService) Set(ctx context.Context, body OrganizationEndpointsOfUpdateOrganizationSlugRequest, organizationID string, opts ...RequestOption) (*OrganizationSlugUpdateView, error) {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.UpdateOrganizationSlug(ctx, UpdateOrganizationSlugParams{ID: id, Body: &body}, opts...)
}

// List answers the open invitations (of the key's own organization when organizationID is empty).
func (s *OrganizationInvitationsService) List(ctx context.Context, organizationID string, opts ...RequestOption) ([]InvitationView, error) {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.GetOrganizationInvitations(ctx, GetOrganizationInvitationsParams{ID: id}, opts...)
}

// Invite invites a person (to the key's own organization when organizationID is empty).
func (s *OrganizationInvitationsService) Invite(ctx context.Context, body OrganizationEndpointsOfInviteWorkerRequest, organizationID string, opts ...RequestOption) (*InvitationView, error) {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.InviteWorker(ctx, InviteWorkerParams{ID: id, Body: &body}, opts...)
}

// Revoke revokes an invitation.
func (s *OrganizationInvitationsService) Revoke(ctx context.Context, invitationID string, opts ...RequestOption) error {
	return s.client.Raw.RevokeInvitation(ctx, RevokeInvitationParams{ID: invitationID}, opts...)
}

// List answers the members.
func (s *OrganizationMembersService) List(ctx context.Context, opts ...RequestOption) ([]MembershipView, error) {
	return s.client.Raw.ListWorkers(ctx, opts...)
}

// Remove removes a member (from the key's own organization when organizationID is empty).
func (s *OrganizationMembersService) Remove(ctx context.Context, userID, organizationID string, opts ...RequestOption) error {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return err
	}
	return s.client.Raw.RemoveWorker(ctx, RemoveWorkerParams{OrganizationID: id, UserID: userID}, opts...)
}

// AssignPositions gives a member positions (in the key's own organization when organizationID is empty).
func (s *OrganizationMembersService) AssignPositions(ctx context.Context, userID string, body WorkersEndpointsOfAssignPositionsRequest, organizationID string, opts ...RequestOption) (*MembershipView, error) {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.AssignWorkerPositions(ctx, AssignWorkerPositionsParams{OrganizationID: id, UserID: userID, Body: &body}, opts...)
}

// List answers the positions.
func (s *OrganizationPositionsService) List(ctx context.Context, opts ...RequestOption) ([]PositionView, error) {
	return s.client.Raw.ListPositions(ctx, opts...)
}

// Operations answers the catalogue of operations a position may allow.
func (s *OrganizationPositionsService) Operations(ctx context.Context, opts ...RequestOption) (*OperationCatalogView, error) {
	return s.client.Raw.GetOperationCatalog(ctx, opts...)
}

// Create makes a position.
func (s *OrganizationPositionsService) Create(ctx context.Context, body CreatePositionCommand, opts ...RequestOption) (*PositionView, error) {
	return s.client.Raw.CreatePosition(ctx, CreatePositionParams{Body: &body}, opts...)
}

// Update changes a position.
func (s *OrganizationPositionsService) Update(ctx context.Context, positionID string, body WorkersEndpointsOfUpdatePositionRequest, opts ...RequestOption) (*PositionView, error) {
	return s.client.Raw.UpdatePosition(ctx, UpdatePositionParams{ID: positionID, Body: &body}, opts...)
}

// Delete deletes a position.
func (s *OrganizationPositionsService) Delete(ctx context.Context, positionID string, opts ...RequestOption) error {
	return s.client.Raw.DeletePosition(ctx, DeletePositionParams{ID: positionID}, opts...)
}

// HostPolicy answers the organization's host policy.
func (s *OrganizationSettingsService) HostPolicy(ctx context.Context, opts ...RequestOption) (*OrganizationHostPolicyView, error) {
	return s.client.Raw.GetOrganizationSettingsHostPolicy(ctx, opts...)
}

// SetHostPolicy sets the organization's host policy.
func (s *OrganizationSettingsService) SetHostPolicy(ctx context.Context, body SetOrganizationHostPolicyRequest, opts ...RequestOption) error {
	return s.client.Raw.SetOrganizationSettingsHostPolicy(ctx, SetOrganizationSettingsHostPolicyParams{Body: &body}, opts...)
}

// HubToken answers whether a hub token is set; the token itself is never answered.
func (s *OrganizationSettingsService) HubToken(ctx context.Context, opts ...RequestOption) (*OrganizationHubTokenView, error) {
	return s.client.Raw.GetOrganizationSettingsHubToken(ctx, opts...)
}

// SetHubToken sets the organization's hub token.
func (s *OrganizationSettingsService) SetHubToken(ctx context.Context, body SetOrganizationHubTokenRequest, opts ...RequestOption) error {
	return s.client.Raw.SetOrganizationSettingsHubToken(ctx, SetOrganizationSettingsHubTokenParams{Body: &body}, opts...)
}

// ClearHubToken removes the organization's hub token.
func (s *OrganizationSettingsService) ClearHubToken(ctx context.Context, opts ...RequestOption) error {
	return s.client.Raw.ClearOrganizationSettingsHubToken(ctx, opts...)
}

// Notifications answers the calling person's notifications: which kinds come by e-mail and by browser push, and the
// kinds there are.
func (s *OrganizationSettingsService) Notifications(ctx context.Context, opts ...RequestOption) (*PersonNotificationSettingsView, error) {
	var out *PersonNotificationSettingsView
	err := s.client.do(ctx, "GetOrganizationSettingsNotifications", nil, &out, opts)
	return out, err
}

// SetNotifications sets which kinds the calling person gets by e-mail and by browser push.
func (s *OrganizationSettingsService) SetNotifications(ctx context.Context, body SetNotificationSettingsRequest, opts ...RequestOption) error {
	return s.client.do(ctx, "SetOrganizationSettingsNotifications", &RequestArgs{Body: &body}, nil, opts)
}

// TestEmail sends a test e-mail to the calling person and answers where it went.
func (s *OrganizationSettingsService) TestEmail(ctx context.Context, opts ...RequestOption) (*TestEmailView, error) {
	var out *TestEmailView
	err := s.client.do(ctx, "TestOrganizationSettingsEmail", nil, &out, opts)
	return out, err
}

// BrowserPush answers whether browser push is available, its public key, and how many of the person's browsers are
// subscribed.
func (s *OrganizationSettingsService) BrowserPush(ctx context.Context, opts ...RequestOption) (*BrowserPushView, error) {
	var out *BrowserPushView
	err := s.client.do(ctx, "GetOrganizationSettingsBrowserPush", nil, &out, opts)
	return out, err
}

// SubscribeBrowserPush subscribes a browser to push, with its push subscription's Endpoint, P256dh and Auth.
func (s *OrganizationSettingsService) SubscribeBrowserPush(ctx context.Context, body SubscribeBrowserPushRequest, opts ...RequestOption) error {
	return s.client.do(ctx, "SubscribeOrganizationSettingsBrowserPush", &RequestArgs{Body: &body}, nil, opts)
}

// UnsubscribeBrowserPush unsubscribes the browser of that push Endpoint.
func (s *OrganizationSettingsService) UnsubscribeBrowserPush(ctx context.Context, body UnsubscribeBrowserPushRequest, opts ...RequestOption) error {
	return s.client.do(ctx, "UnsubscribeOrganizationSettingsBrowserPush", &RequestArgs{Body: &body}, nil, opts)
}
