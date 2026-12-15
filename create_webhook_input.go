package sigvard

// CreateWebhookInput is a webhook to add to the organization (Webhooks.Create).
type CreateWebhookInput struct {
	// URL is the https address on the public internet the events are posted to.
	URL string
	// Kinds are the event types to post, such as run.completed or endpoint.ready (the constants of package
	// sigvard/webhooks, all but webhook.test).
	Kinds []string
	// Format is WebhookFormatJSON (the default when empty) or WebhookFormatSlack.
	Format WebhookFormat
	// Secret is what the posts are signed with: 32 to 512 printable characters without spaces. When empty, the SDK
	// generates one with crypto/rand and answers it once in CreatedWebhook.Secret; the platform never answers it back.
	Secret string
}
