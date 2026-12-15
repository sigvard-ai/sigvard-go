package sigvard

// NoticesRunService holds a run's own notifications: mark one read or unread, or all of them read.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type NoticesRunService struct {
	client *Client
}

func newNoticesRunService(c *Client) *NoticesRunService {
	return &NoticesRunService{client: c}
}
