package sigvard

// BillingReceiptsService holds receipts of payments and of plan payments: read, as PDF, or mailed again.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingReceiptsService struct {
	client *Client
}

func newBillingReceiptsService(c *Client) *BillingReceiptsService {
	return &BillingReceiptsService{client: c}
}
