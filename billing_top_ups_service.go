package sigvard

// BillingTopUpsService holds top-ups: the terms, the list, one of them, starting one and waiting for its payment.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingTopUpsService struct {
	client *Client
}

func newBillingTopUpsService(c *Client) *BillingTopUpsService {
	return &BillingTopUpsService{client: c}
}
