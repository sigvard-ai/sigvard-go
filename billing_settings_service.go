package sigvard

// BillingSettingsService holds billing settings and profile: read, and (owner-only billing:pay) change.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingSettingsService struct {
	client *Client
}

func newBillingSettingsService(c *Client) *BillingSettingsService {
	return &BillingSettingsService{client: c}
}
