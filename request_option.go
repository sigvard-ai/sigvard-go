package sigvard

import "time"

// RequestOption sets one call's options, each over the client's default. Cancellation and the deadline of
// the whole call come from its context.
type RequestOption func(*requestConfig)

// WithRequestTimeout sets the time one attempt of this call may take.
func WithRequestTimeout(d time.Duration) RequestOption {
	return func(c *requestConfig) { c.timeout = &d }
}

// WithRequestMaxRetries sets how many times a retryable failure of this call is tried again.
func WithRequestMaxRetries(n int) RequestOption {
	return func(c *requestConfig) { c.maxRetries = &n }
}

// WithIdempotencyKey sets the Idempotency-Key of an operation that takes one; without it the client generates one and
// sends the same on every retry of the call.
func WithIdempotencyKey(key string) RequestOption {
	return func(c *requestConfig) { c.idempotencyKey = key }
}

// WithRequestHeader adds a header to this call.
func WithRequestHeader(name, value string) RequestOption {
	return func(c *requestConfig) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[name] = value
	}
}

// WithFileAnswer reads the answer as a file (an io.ReadCloser the caller closes) rather than JSON: statements,
// receipts, exports.
func WithFileAnswer() RequestOption {
	return func(c *requestConfig) { c.fileAnswer = true }
}
