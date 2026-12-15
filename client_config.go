package sigvard

import (
	"log/slog"
	"net/http"
	"time"
)

// clientConfig is what the options of NewClient set.
type clientConfig struct {
	apiKey      string
	accessToken string
	tokenSource TokenSource
	baseURL     string
	httpClient  *http.Client
	timeout     time.Duration
	maxRetries  int
	headers     map[string]string
	logger      *slog.Logger
	hubURLs     map[string]string
}

// clone answers a copy whose maps can be changed alone.
func (c clientConfig) clone() clientConfig {
	copied := c
	copied.headers = make(map[string]string, len(c.headers))
	for name, value := range c.headers {
		copied.headers[name] = value
	}
	copied.hubURLs = make(map[string]string, len(c.hubURLs))
	for name, value := range c.hubURLs {
		copied.hubURLs[name] = value
	}
	return copied
}
