package inference

import (
	"context"
	"math/rand/v2"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/sigvard-ai/sigvard-go/internal/useragent"
)

// modulePath is the Sigvard Go SDK's module, whose version the client names in its headers.
const modulePath = "github.com/sigvard-ai/sigvard-go"

// Client is a small OpenAI-compatible client of one endpoint, authorized by the endpoint's key. It
// is safe for concurrent use. Printing it, logging it or writing it as JSON never shows the key.
type Client struct {
	// Chat: Chat.Completions, POST /chat/completions.
	Chat *ChatService
	// Completions: POST /completions.
	Completions *CompletionsService
	// Models: GET /models.
	Models *ModelsService

	transport *transport
}

// NewClient makes a client of the endpoint whose key is given (Inference.Keys.Create answers it once). It refuses a
// missing key and a personal access key (sgvpat_): an endpoint is called with one of its own keys. It makes no call.
func NewClient(key string, opts ...Option) (*Client, error) {
	cfg := config{baseURL: DefaultBaseURL, timeout: 10 * time.Minute, maxRetries: 2, sleep: sleepContext, random: rand.Float64}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	t := &transport{key: endpointKey(key), config: cfg}
	if key == "" {
		return nil, t.fail(&Error{Kind: KindInvalidRequest, Message: "Give the endpoint's key: Inference.Keys.Create answers it once."})
	}
	if strings.HasPrefix(key, "sgvpat_") {
		return nil, t.fail(&Error{Kind: KindInvalidRequest,
			Message: "That is a personal access key: an endpoint is called with one of its own keys (Inference.Keys.Create)."})
	}
	if t.config.httpClient == nil {
		t.config.httpClient = &http.Client{}
	}
	t.config.baseURL = strings.TrimRight(t.config.baseURL, "/")
	headers := map[string]string{
		"X-Sigvard-Client": "sigvard-go/" + moduleVersion(),
		"User-Agent":       useragent.Build(moduleVersion()),
	}
	for name, value := range cfg.headers {
		headers[name] = value
	}
	t.config.headers = headers
	return &Client{
		Chat:        &ChatService{Completions: &ChatCompletionsService{transport: t}},
		Completions: &CompletionsService{transport: t},
		Models:      &ModelsService{transport: t},
		transport:   t,
	}, nil
}

// BaseURL answers the inference host this client calls.
func (c *Client) BaseURL() string {
	return c.transport.config.baseURL
}

// OpenAIOptions answers what another OpenAI client needs to call this endpoint: its base URL and the endpoint's key.
// Keep it out of logs.
func (c *Client) OpenAIOptions() OpenAIOptions {
	return OpenAIOptions{BaseURL: c.BaseURL(), APIKey: string(c.transport.key)}
}

// String shows the base URL, never the key.
func (c *Client) String() string {
	return "inference.Client{BaseURL:" + c.BaseURL() + "}"
}

// GoString shows the base URL, never the key.
func (c *Client) GoString() string {
	return c.String()
}

// MarshalJSON writes the base URL, never the key.
func (c *Client) MarshalJSON() ([]byte, error) {
	return []byte(`{"baseUrl":"` + strings.ReplaceAll(c.BaseURL(), `"`, `\"`) + `"}`), nil
}

// moduleVersion answers the Sigvard Go SDK's version as the program was built with it ("devel" in its own tests).
func moduleVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "devel"
	}
	for _, dep := range info.Deps {
		if dep.Path == modulePath {
			if dep.Replace != nil && dep.Replace.Version != "" {
				return strings.TrimPrefix(dep.Replace.Version, "v")
			}
			return strings.TrimPrefix(dep.Version, "v")
		}
	}
	if info.Main.Path == modulePath && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "devel"
}

// sleepContext waits d, or answers the context's error when it ends first.
func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
