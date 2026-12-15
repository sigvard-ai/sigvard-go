package sigvard

// BillingStorageService holds storage: use, history, a fresh measurement, the packs, and (spends money) setting a
// pack.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingStorageService struct {
	client *Client
}

func newBillingStorageService(c *Client) *BillingStorageService {
	return &BillingStorageService{client: c}
}
