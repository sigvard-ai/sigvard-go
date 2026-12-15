package sigvard

// BillingAutoTopUpService holds automatic top-ups: read, and (owner-only billing:pay, spends money) set.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingAutoTopUpService struct {
	client *Client
}

func newBillingAutoTopUpService(c *Client) *BillingAutoTopUpService {
	return &BillingAutoTopUpService{client: c}
}
