package sigvard

import (
	"context"
	"log/slog"
	"net/http"
)

// hubConnectionConfig is what one hub connection needs from its client.
type hubConnectionConfig struct {
	// url is the hub's address, https://.../app/runs/hub.
	url string
	// token answers a valid access token.
	token func(ctx context.Context) (string, error)
	// invalidate forgets a token the hub refused, so the next token renews it; it answers whether a renewal is possible.
	invalidate func(token string) bool
	httpClient *http.Client
	headers    map[string]string
	logger     *slog.Logger
	timings    liveTimings
}
