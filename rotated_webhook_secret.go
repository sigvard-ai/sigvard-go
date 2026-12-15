package sigvard

// RotatedWebhookSecret is a webhook's new secret: posts are signed with it at once. Keep it, it is never answered
// again.
type RotatedWebhookSecret struct {
	Secret string `json:"secret"`
}
