package sigvard

// CreatedWebhook is a webhook just added, with the secret its posts are signed with: keep it, it is never answered
// again.
type CreatedWebhook struct {
	OrganizationWebhookView
	// Secret is the secret given, or the one the SDK generated.
	Secret string `json:"secret"`
}
