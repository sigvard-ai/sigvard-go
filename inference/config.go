package inference

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// config is what the options of NewClient set.
type config struct {
	baseURL     string
	httpClient  *http.Client
	timeout     time.Duration
	maxRetries  int
	headers     map[string]string
	logger      *slog.Logger
	errorMapper func(*Error) error
	// sleep and random are replaced by the tests.
	sleep  func(ctx context.Context, d time.Duration) error
	random func() float64
}
