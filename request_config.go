package sigvard

import "time"

// requestConfig is what the per-call options set; a nil field keeps the client's default.
type requestConfig struct {
	timeout        *time.Duration
	maxRetries     *int
	idempotencyKey string
	headers        map[string]string
	fileAnswer     bool
}

func newRequestConfig(opts []RequestOption) requestConfig {
	var config requestConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&config)
		}
	}
	return config
}
