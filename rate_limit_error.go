package sigvard

import "time"

// RateLimitError says that a rate limit was met (429) and the retries were used up.
type RateLimitError struct {
	*ErrorInfo
	// RetryAfter is how long the platform asked to wait, when it said.
	RetryAfter time.Duration
	// Limit is the limit met: "key" (the key's own), "organization" (all its keys together) or "caller" (a person or an
	// address), when the platform named it.
	Limit string
}
