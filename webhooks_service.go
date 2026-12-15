package sigvard

// WebhooksService holds the organization's webhooks: the events posted, signed, to the organization's own servers.
// Owner-only: the key carries org:admin. Check a post with package sigvard/webhooks.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type WebhooksService struct {
	client *Client
}

func newWebhooksService(c *Client) *WebhooksService {
	return &WebhooksService{client: c}
}
