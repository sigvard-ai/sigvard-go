package sigvard

// BillingSubscriptionService holds the subscription: read it and preview a change; with billing:pay, subscribe,
// change, keep, cancel or resume (these spend or commit money).
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingSubscriptionService struct {
	client *Client
}

func newBillingSubscriptionService(c *Client) *BillingSubscriptionService {
	return &BillingSubscriptionService{client: c}
}
