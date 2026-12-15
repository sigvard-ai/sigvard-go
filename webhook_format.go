package sigvard

// WebhookFormat is how a webhook's posts are written: signed JSON events (WebhookFormatJSON), or a message for a Slack
// incoming webhook (WebhookFormatSlack).
type WebhookFormat string

// The formats a webhook's posts take.
const (
	WebhookFormatJSON  WebhookFormat = "json"
	WebhookFormatSlack WebhookFormat = "slack"
)
