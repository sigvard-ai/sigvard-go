package inference

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const testKey = "sgv_endpoint_secret_key"

// hostCall is one call the fake inference host received.
type hostCall struct {
	method string
	path   string
	header http.Header
	body   []byte
}

// hostAnswer writes one answer of the fake host.
type hostAnswer func(w http.ResponseWriter, r *http.Request)

// fakeHost is a scripted inference host: answers queued per `METHOD /path` (the last one repeats), every call
// recorded.
type fakeHost struct {
	server *httptest.Server
	mu     sync.Mutex
	routes map[string][]hostAnswer
	calls  []hostCall
}

func newFakeHost(t *testing.T, routes map[string][]hostAnswer) *fakeHost {
	t.Helper()
	host := &fakeHost{routes: routes}
	host.server = httptest.NewServer(http.HandlerFunc(host.serve))
	t.Cleanup(host.server.Close)
	return host
}

func (h *fakeHost) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	key := r.Method + " " + r.URL.Path
	h.mu.Lock()
	h.calls = append(h.calls, hostCall{method: r.Method, path: r.URL.Path, header: r.Header.Clone(), body: body})
	queue := h.routes[key]
	var answer hostAnswer
	if len(queue) > 0 {
		answer = queue[0]
		if len(queue) > 1 {
			h.routes[key] = queue[1:]
		}
	}
	h.mu.Unlock()
	if answer == nil {
		http.Error(w, "unexpected call "+key, http.StatusTeapot)
		return
	}
	answer(w, r)
}

func (h *fakeHost) allCalls() []hostCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]hostCall(nil), h.calls...)
}

// client answers a client of the fake host under /api/v1 that does not sleep between retries.
func (h *fakeHost) client(t *testing.T, opts ...Option) *Client {
	t.Helper()
	all := append([]Option{WithBaseURL(h.server.URL + "/api/v1"), noSleep()}, opts...)
	client, err := NewClient(testKey, all...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// noSleep makes the retries wait no time, recording nothing.
func noSleep() Option {
	return func(c *config) {
		c.sleep = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }
		c.random = func() float64 { return 0 }
	}
}

func jsonReply(status int, body any, headers ...string) hostAnswer {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
}

func openAIError(status int, typ, code, message string, headers ...string) hostAnswer {
	return jsonReply(status, map[string]any{"error": map[string]any{"message": message, "type": typ, "param": nil, "code": code}},
		append([]string{"X-Sigvard-Request", "req-1"}, headers...)...)
}

// eventStream answers a text/event-stream body written in the given pieces, each flushed on its own, as a network
// delivers it.
func eventStream(pieces ...string) hostAnswer {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Sigvard-Request", "req-9")
		w.WriteHeader(http.StatusOK)
		flusher := w.(http.Flusher)
		for _, piece := range pieces {
			_, _ = io.WriteString(w, piece)
			flusher.Flush()
			time.Sleep(2 * time.Millisecond)
		}
	}
}

// dropReply breaks the connection before an answer.
func dropReply() hostAnswer {
	return func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_, _ = conn.Write([]byte("\x00broken\r\n\r\n"))
			conn.Close()
		}
	}
}

func chatAnswer(text string) map[string]any {
	return map[string]any{
		"id": "chatcmpl-1", "object": "chat.completion", "created": 1, "model": "support-bot",
		"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": text}, "finish_reason": "stop"}},
		"usage":   map[string]any{"prompt_tokens": 3, "completion_tokens": 1, "total_tokens": 4},
	}
}

func chunk(content string, extra ...string) string {
	data := `{"id":"c1","object":"chat.completion.chunk","created":1,"model":"support-bot","choices":[{"index":0,"delta":{"content":` +
		mustJSON(content) + `},"finish_reason":null}]`
	for _, field := range extra {
		data += "," + field
	}
	return data + "}"
}

func mustJSON(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func hi() []ChatMessage {
	return []ChatMessage{{Role: "user", Content: "Hi"}}
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func contains(text, part string) bool {
	return strings.Contains(text, part)
}
