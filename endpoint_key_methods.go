package sigvard

import "context"

// List answers the endpoint's keys, each with its preview, scopes and expiry; never the secret.
func (s *EndpointKeysService) List(ctx context.Context, endpointID string, opts ...RequestOption) ([]DeployKeyView, error) {
	return s.client.Raw.ListDeployKeys(ctx, ListDeployKeysParams{DeployID: endpointID}, opts...)
}

// Create makes a key for the endpoint. The answer's Secret is shown this once and never again: keep it where the
// program reads its secrets, and pass it to Inference.Client. Not tried again on a lost answer.
func (s *EndpointKeysService) Create(ctx context.Context, endpointID string, params DeployKeyRequest, opts ...RequestOption) (*CreatedDeployKeyView, error) {
	return s.client.Raw.CreateDeployKey(ctx, CreateDeployKeyParams{DeployID: endpointID, Body: &params}, opts...)
}

// Revoke revokes a key at once: calls made with it are refused from then on.
func (s *EndpointKeysService) Revoke(ctx context.Context, endpointID, keyID string, opts ...RequestOption) error {
	return s.client.Raw.RevokeDeployKey(ctx, RevokeDeployKeyParams{DeployID: endpointID, KeyID: keyID}, opts...)
}
