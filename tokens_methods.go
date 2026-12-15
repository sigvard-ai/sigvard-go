package sigvard

import "context"

// The methods of client.Tokens, the Go form of the TypeScript SDK's TokensResource. Every method
// needs the owner-only tokens:write. A key's secret is answered once, by Create; nothing reads it again.

// Create makes a key with its scopes and lifetime, in params.OrganizationID (the calling key's own organization when
// empty); the answer holds the secret, shown this one time.
func (s *TokensService) Create(ctx context.Context, params CreateTokenParams, opts ...RequestOption) (*CreatedPersonalAccessTokenDto, error) {
	organizationID, err := s.client.currentOrganization(ctx, params.OrganizationID)
	if err != nil {
		return nil, err
	}
	body := CreatePersonalAccessTokenCommand{Name: &params.Name, OrganizationID: &organizationID, Scopes: params.Scopes,
		LifetimeDays: params.LifetimeDays}
	return s.client.Raw.CreatePersonalAccessToken(ctx, CreatePersonalAccessTokenParams{Body: &body}, opts...)
}

// Mine answers the caller's own keys.
func (s *TokensService) Mine(ctx context.Context, opts ...RequestOption) ([]PersonalAccessTokenDto, error) {
	return s.client.Raw.GetMyPersonalAccessTokens(ctx, opts...)
}

// List answers every key of the organization (the key's own when organizationID is empty).
func (s *TokensService) List(ctx context.Context, organizationID string, opts ...RequestOption) ([]PersonalAccessTokenDto, error) {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.GetOrganizationPersonalAccessTokens(ctx, GetOrganizationPersonalAccessTokensParams{OrganizationID: id}, opts...)
}

// Usage answers how the organization's keys were used over the last Days, or one key's use (TokenID). params may be
// nil; its OrganizationID, when empty, is the key's own organization.
func (s *TokensService) Usage(ctx context.Context, params *GetOrganizationPersonalAccessTokenUsageParams, opts ...RequestOption) (*PersonalAccessTokenUsageDto, error) {
	var p GetOrganizationPersonalAccessTokenUsageParams
	if params != nil {
		p = *params
	}
	id, err := s.client.currentOrganization(ctx, p.OrganizationID)
	if err != nil {
		return nil, err
	}
	p.OrganizationID = id
	return s.client.Raw.GetOrganizationPersonalAccessTokenUsage(ctx, p, opts...)
}

// Settings answers the limits keys are created under: the scopes on offer, the longest lifetime.
func (s *TokensService) Settings(ctx context.Context, opts ...RequestOption) (*PersonalAccessTokenSettingsDto, error) {
	return s.client.Raw.GetPersonalAccessTokenSettings(ctx, opts...)
}

// Revoke revokes one key: from now on it is refused when exchanged for an access token, and it stays listed. An
// access token it was already exchanged for keeps working until it expires, at most 60 minutes later.
func (s *TokensService) Revoke(ctx context.Context, tokenID string, opts ...RequestOption) error {
	return s.client.Raw.RevokePersonalAccessToken(ctx, RevokePersonalAccessTokenParams{TokenID: tokenID}, opts...)
}

// RevokeAll revokes every key of the organization (the key's own when organizationID is empty), this client's own
// included; access tokens they were already exchanged for keep working until they expire, at most 60 minutes later.
func (s *TokensService) RevokeAll(ctx context.Context, organizationID string, opts ...RequestOption) (*RevokedPersonalAccessTokensDto, error) {
	id, err := s.client.currentOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	return s.client.Raw.RevokeOrganizationPersonalAccessTokens(ctx, RevokeOrganizationPersonalAccessTokensParams{OrganizationID: id}, opts...)
}

// Delete deletes a revoked or ended key from the list.
func (s *TokensService) Delete(ctx context.Context, tokenID string, opts ...RequestOption) error {
	return s.client.Raw.DeletePersonalAccessToken(ctx, DeletePersonalAccessTokenParams{TokenID: tokenID}, opts...)
}
