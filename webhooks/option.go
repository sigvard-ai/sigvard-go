package webhooks

import "time"

// Option sets one of Verify's options.
type Option func(*verifyConfig)

// WithOtherSecrets accepts a post signed with any of these secrets too: while a webhook's secret rotates, give the
// new one to Verify and the old one here (or the other way round).
func WithOtherSecrets(secrets ...string) Option {
	return func(c *verifyConfig) { c.otherSecrets = append(c.otherSecrets, secrets...) }
}

// WithTolerance sets how far the signed time may be from now before the post is refused as a replay, in whole
// seconds. Default DefaultTolerance (300 seconds); 0 or more.
func WithTolerance(d time.Duration) Option {
	return func(c *verifyConfig) { c.tolerance = d }
}

// WithNow sets the time to check against; now when not given.
func WithNow(now time.Time) Option {
	return func(c *verifyConfig) { c.now = func() time.Time { return now } }
}
