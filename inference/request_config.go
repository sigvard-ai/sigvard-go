package inference

import "time"

// requestConfig is what the per-call options set; a nil field keeps the client's default.
type requestConfig struct {
	timeout    *time.Duration
	maxRetries *int
	headers    map[string]string
}

func newRequestConfig(opts []RequestOption) requestConfig {
	var call requestConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&call)
		}
	}
	return call
}
