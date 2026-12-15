package sigvard

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeCall is one call the fake API received.
type fakeCall struct {
	method string
	path   string
	query  string
	header http.Header
	body   []byte
}

// fakeAnswer writes one answer of the fake API; the call is given to answers that depend on it.
type fakeAnswer func(w http.ResponseWriter, call fakeCall)

// fakeAPI is a scripted API: answers queued per `METHOD /path` (the last one repeats), every call recorded.
type fakeAPI struct {
	t      *testing.T
	server *httptest.Server
	mu     sync.Mutex
	routes map[string][]fakeAnswer
	calls  []fakeCall
}

func newFakeAPI(t *testing.T, routes map[string][]fakeAnswer) *fakeAPI {
	t.Helper()
	api := &fakeAPI{t: t, routes: routes}
	api.server = httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(api.server.Close)
	return api
}

func (api *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	call := fakeCall{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, header: r.Header.Clone(), body: body}
	key := r.Method + " " + r.URL.Path
	api.mu.Lock()
	api.calls = append(api.calls, call)
	queue := api.routes[key]
	var answer fakeAnswer
	if len(queue) > 0 {
		answer = queue[0]
		if len(queue) > 1 {
			api.routes[key] = queue[1:]
		}
	}
	api.mu.Unlock()
	if answer == nil {
		http.Error(w, "unexpected call "+key, http.StatusTeapot)
		return
	}
	answer(w, call)
}

// baseURL is the fake API's address in the place of https://tuning.sigvard.ai/api.
func (api *fakeAPI) baseURL() string {
	return api.server.URL + "/api"
}

// callsTo answers the calls whose path ends with suffix.
func (api *fakeAPI) callsTo(suffix string) []fakeCall {
	api.mu.Lock()
	defer api.mu.Unlock()
	var out []fakeCall
	for _, call := range api.calls {
		if strings.HasSuffix(call.path, suffix) {
			out = append(out, call)
		}
	}
	return out
}

func (api *fakeAPI) allCalls() []fakeCall {
	api.mu.Lock()
	defer api.mu.Unlock()
	return append([]fakeCall(nil), api.calls...)
}

func jsonAnswer(status int, body any, headers ...string) fakeAnswer {
	return func(w http.ResponseWriter, _ fakeCall) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
}

func okAnswer(data any) fakeAnswer {
	return jsonAnswer(200, map[string]any{"isSuccess": true, "resultCode": 0, "message": "", "data": data})
}

func refusedAnswer(message string, resultCode, status int, headers ...string) fakeAnswer {
	return jsonAnswer(status, map[string]any{"isSuccess": false, "resultCode": resultCode, "message": message}, headers...)
}

// dropAnswer breaks the connection before an answer: a few bytes that are no HTTP answer, then the close (so that
// net/http itself does not send the request again on a fresh connection).
func dropAnswer() fakeAnswer {
	return func(w http.ResponseWriter, _ fakeCall) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_, _ = conn.Write([]byte("\x00broken\r\n\r\n"))
			conn.Close()
		}
	}
}

// fakeJWT answers an access token whose payload carries the given claims.
func fakeJWT(claims map[string]any) string {
	encode := func(value any) string {
		data, _ := json.Marshal(value)
		return base64.RawURLEncoding.EncodeToString(data)
	}
	return encode(map[string]any{"alg": "none"}) + "." + encode(claims) + ".sig"
}

// exchangeAnswer answers the key exchange with a token of the organization that ends in the given minutes.
func exchangeAnswer(org string, minutes int) fakeAnswer {
	ends := time.Now().Add(time.Duration(minutes) * time.Minute)
	return okAnswer(map[string]any{
		"accessToken": fakeJWT(map[string]any{"orgId": org, "perm": []string{"runs:read"}, "exp": ends.Unix()}),
		"expiresAt":   ends.UTC().Format(time.RFC3339),
	})
}

func mustEqual[T comparable](t *testing.T, got, want T, what string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

func mustLen[T any](t *testing.T, list []T, want int, what string) {
	t.Helper()
	if len(list) != want {
		t.Fatalf("%s: got %d, want %d (%s)", what, len(list), want, fmt.Sprint(list))
	}
}
