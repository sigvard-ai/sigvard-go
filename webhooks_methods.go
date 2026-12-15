package sigvard

import "context"

// The methods of client.Webhooks, the Go form of the TypeScript SDK's WebhooksResource: the
// events posted, signed, to the organization's own servers. Owner-only: the key carries org:admin. Check a post with
// webhooks.Verify of package github.com/sigvard-ai/sigvard-go/webhooks.

// List answers the organization's webhooks, the event types they may name with their descriptions, and the most it
// keeps.
func (s *WebhooksService) List(ctx context.Context, opts ...RequestOption) (*OrganizationWebhooksView, error) {
	return s.client.Raw.ListOrganizationWebhooks(ctx, opts...)
}

// Create adds a webhook and answers it with its secret (the caller's, or one generated here): keep it, it is shown
// only now.
func (s *WebhooksService) Create(ctx context.Context, input CreateWebhookInput, opts ...RequestOption) (*CreatedWebhook, error) {
	secret, err := webhookSecret("AddOrganizationWebhook", input.Secret)
	if err != nil {
		return nil, err
	}
	format := input.Format
	if format == "" {
		format = WebhookFormatJSON
	}
	kinds := append([]string{}, input.Kinds...)
	body := AddOrganizationWebhookRequest{URL: &input.URL, Kinds: kinds, Format: Ptr(string(format)), Secret: &secret}
	webhook, err := s.client.Raw.AddOrganizationWebhook(ctx, AddOrganizationWebhookParams{Body: &body}, opts...)
	if err != nil {
		return nil, err
	}
	created := &CreatedWebhook{Secret: secret}
	if webhook != nil {
		created.OrganizationWebhookView = *webhook
	}
	return created, nil
}

// Enable turns a webhook on again: events are posted to it from now on.
func (s *WebhooksService) Enable(ctx context.Context, webhookID string, opts ...RequestOption) error {
	return s.client.Raw.SwitchOrganizationWebhook(ctx, SwitchOrganizationWebhookParams{WebhookID: webhookID,
		Body: &SwitchOrganizationWebhookRequest{Enabled: Ptr(true)}}, opts...)
}

// Disable turns a webhook off, while its receiver is down: nothing is posted to it until it is on again.
func (s *WebhooksService) Disable(ctx context.Context, webhookID string, opts ...RequestOption) error {
	return s.client.Raw.SwitchOrganizationWebhook(ctx, SwitchOrganizationWebhookParams{WebhookID: webhookID,
		Body: &SwitchOrganizationWebhookRequest{Enabled: Ptr(false)}}, opts...)
}

// RotateSecret replaces a webhook's secret with secret (or, when empty, one generated here); posts are signed with it
// at once. While the receiver changes over, give webhooks.Verify both the old and the new secret.
func (s *WebhooksService) RotateSecret(ctx context.Context, webhookID, secret string, opts ...RequestOption) (*RotatedWebhookSecret, error) {
	next, err := webhookSecret("ReplaceOrganizationWebhookSecret", secret)
	if err != nil {
		return nil, err
	}
	err = s.client.Raw.ReplaceOrganizationWebhookSecret(ctx, ReplaceOrganizationWebhookSecretParams{WebhookID: webhookID,
		Body: &ReplaceOrganizationWebhookSecretRequest{Secret: &next}}, opts...)
	if err != nil {
		return nil, err
	}
	return &RotatedWebhookSecret{Secret: next}, nil
}

// Delete removes a webhook.
func (s *WebhooksService) Delete(ctx context.Context, webhookID string, opts ...RequestOption) error {
	return s.client.Raw.RemoveOrganizationWebhook(ctx, RemoveOrganizationWebhookParams{WebhookID: webhookID}, opts...)
}

// Test posts a webhook.test event to a webhook now and answers its delivery.
func (s *WebhooksService) Test(ctx context.Context, webhookID string, opts ...RequestOption) (*WebhookDeliveryView, error) {
	return s.client.Raw.TestOrganizationWebhook(ctx, TestOrganizationWebhookParams{WebhookID: webhookID}, opts...)
}

// Deliveries answers the latest 50 deliveries to the organization's webhooks: event, address, status code, tries and
// times.
func (s *WebhooksService) Deliveries(ctx context.Context, opts ...RequestOption) ([]WebhookDeliveryView, error) {
	return s.client.Raw.ListWebhookDeliveries(ctx, opts...)
}
