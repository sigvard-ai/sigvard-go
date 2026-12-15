package sigvard

// BillingPublicService holds the public card catalogue and pricing, which need no key.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingPublicService struct {
	client *Client
}

func newBillingPublicService(c *Client) *BillingPublicService {
	return &BillingPublicService{client: c}
}
