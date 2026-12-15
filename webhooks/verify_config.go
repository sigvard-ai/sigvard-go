package webhooks

import "time"

// verifyConfig is what the options of Verify set.
type verifyConfig struct {
	otherSecrets []string
	tolerance    time.Duration
	now          func() time.Time
}
