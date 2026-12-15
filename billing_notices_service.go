package sigvard

// BillingNoticesService holds billing notices: the list, and marking them read or unread.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingNoticesService struct {
	client *Client
}

func newBillingNoticesService(c *Client) *BillingNoticesService {
	return &BillingNoticesService{client: c}
}
