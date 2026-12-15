package sigvard

// OrganizationEventsFrame is the first frame of org:{org}:events: what the connection follows. On the runs hub Topics
// names the organization's topics the key may read and Runs the kinds of run frames forwarded; on the inference hub
// only Topics comes.
type OrganizationEventsFrame struct {
	Topics []string `json:"topics"`
	Runs   []string `json:"runs,omitempty"`
}
