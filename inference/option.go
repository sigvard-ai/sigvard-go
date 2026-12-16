package inference

import (
	"log/slog"
	"net/http"
	"time"
)

// Option sets how a client is made (NewClient).
type Option func(*config)

// WithBaseURL sets the inference host's OpenAI-compatible API. Default https://inference.sigvard.ai/api/v1.
func WithBaseURL(baseURL string) Option {
	return func(c *config) { c.baseURL = baseURL }
}

// WithHTTPClient sets the *http.Client the calls go through (proxies, tests). Default a client of its own.
func WithHTTPClient(client *http.Client) Option {
	return func(c *config) { c.httpClient = client }
}

// WithTimeout sets how long one call may wait for its answer (for a stream: for its start). Default 10 minutes, the
// time the host gives an answer.
func WithTimeout(d time.Duration) Option {
	return func(c *config) { c.timeout = d }
}

// WithMaxRetries sets how many times a call that may be repeated is tried again (a rate limit, a busy endpoint).
// Default 2.
func WithMaxRetries(n int) Option {
	return func(c *config) { c.maxRetries = n }
}

// WithHeader adds a header to every call; it replaces the SDK's own header of that name (User-Agent,
// X-Sigvard-Client), whatever its letter case.
func WithHeader(name, value string) Option {
	return func(c *config) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[http.CanonicalHeaderKey(name)] = value
	}
}

// WithLogger logs the retries at debug level: the operation, the attempt and the wait; never the key or a body.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) { c.logger = logger }
}

// WithErrorMapper turns every *Error the client answers into the error mapper answers (the Sigvard client's
// Inference.Client gives one that answers the SDK's error classes). The mapper must not answer nil.
func WithErrorMapper(mapper func(*Error) error) Option {
	return func(c *config) { c.errorMapper = mapper }
}
