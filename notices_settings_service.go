package sigvard

// NoticesSettingsService holds the caller's notification settings: e-mail, a test e-mail, and browser push.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type NoticesSettingsService struct {
	client *Client
}

func newNoticesSettingsService(c *Client) *NoticesSettingsService {
	return &NoticesSettingsService{client: c}
}
