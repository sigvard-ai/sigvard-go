package sigvard

// NoticesService holds notices about runs: the organization's list, a run's own notifications, and the caller's
// notification settings. Billing notices live in Billing.Notices.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type NoticesService struct {
	client *Client
	// Run: A run's own notifications: mark one read or unread, or all of them read.
	Run *NoticesRunService
	// Settings: The caller's notification settings: e-mail, a test e-mail, and browser push.
	Settings *NoticesSettingsService
}

func newNoticesService(c *Client) *NoticesService {
	return &NoticesService{client: c, Run: newNoticesRunService(c), Settings: newNoticesSettingsService(c)}
}
