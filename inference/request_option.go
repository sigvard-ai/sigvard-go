package inference

import "time"

// RequestOption sets one call's options, each over the client's default. Cancellation and the caller's deadline come
// from the call's context.
type RequestOption func(*requestConfig)

// WithRequestTimeout sets how long this call may wait for its answer (for a stream: for its start).
func WithRequestTimeout(d time.Duration) RequestOption {
	return func(c *requestConfig) { c.timeout = &d }
}

// WithRequestMaxRetries sets how many times this call is tried again, when it may be.
func WithRequestMaxRetries(n int) RequestOption {
	return func(c *requestConfig) { c.maxRetries = &n }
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
