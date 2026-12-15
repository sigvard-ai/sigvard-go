package sigvard

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// transportConfig is what the transport is made with.
type transportConfig struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	maxRetries int
	headers    map[string]string
	session    *session
	logger     *slog.Logger
	// sleep waits before a retry; replaced in tests.
	sleep func(ctx context.Context, d time.Duration) error
	// random answers a number in [0, 1) for the backoff's jitter; replaced in tests.
	random func() float64
}
