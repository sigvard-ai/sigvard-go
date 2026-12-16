package sigvard

import (
	"log/slog"
	"net/http"
	"time"
)

// Option sets how a client is made (NewClient). Give WithAPIKey, or WithAccessToken / WithTokenSource.
type Option func(*clientConfig)

// WithAPIKey gives a personal access key (sgvpat_...) from the API portal. It is sent only to the key exchange, which
// answers the short-lived access token every other call carries.
func WithAPIKey(key string) Option {
	return func(c *clientConfig) { c.apiKey = key }
}

// WithAccessToken gives an access token the caller already holds; it is not renewed.
func WithAccessToken(token string) Option {
	return func(c *clientConfig) { c.accessToken = token }
}

// WithTokenSource gives a function that answers a fresh access token; the client calls it at the start and whenever
// the token it holds nears its end or is refused.
func WithTokenSource(source TokenSource) Option {
	return func(c *clientConfig) { c.tokenSource = source }
}

// WithBaseURL sets the API's address. Default https://tuning.sigvard.ai/api.
func WithBaseURL(baseURL string) Option {
	return func(c *clientConfig) { c.baseURL = baseURL }
}

// WithHTTPClient sets the *http.Client the calls go through (proxies, tests). Default a client of its own.
func WithHTTPClient(client *http.Client) Option {
	return func(c *clientConfig) { c.httpClient = client }
}

// WithTimeout sets the time one attempt may take to answer. Default 60 seconds.
func WithTimeout(d time.Duration) Option {
	return func(c *clientConfig) { c.timeout = d }
}

// WithMaxRetries sets how many times a retryable failure is tried again. Default 2.
func WithMaxRetries(n int) Option {
	return func(c *clientConfig) { c.maxRetries = n }
}

// WithHeader adds a header sent with every call; it replaces the SDK's own header of that name (User-Agent,
// X-Sigvard-Client), whatever its letter case.
func WithHeader(name, value string) Option {
	return func(c *clientConfig) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[http.CanonicalHeaderKey(name)] = value
	}
}

// WithLogger sets where the client reports what it does (retries, waits) at debug level; it never passes a key or an
// access token. Default nothing is logged.
func WithLogger(logger *slog.Logger) Option {
	return func(c *clientConfig) { c.logger = logger }
}

// WithHubURLs sets live-channel hub addresses that replace the ones derived from the base URL, by hub name, such as
// {"runs": "https://hubs.example.com/runs/hub"}.
func WithHubURLs(urls map[string]string) Option {
	return func(c *clientConfig) {
		if c.hubURLs == nil {
			c.hubURLs = map[string]string{}
		}
		for name, value := range urls {
			c.hubURLs[name] = value
		}
	}
}
