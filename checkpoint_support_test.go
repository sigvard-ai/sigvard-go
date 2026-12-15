package sigvard

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The fixtures of the training-results tests (checkpoints, evaluation, sweeps, flows; roadmap item F50.5), the Go
// form of the TypeScript SDK's test/trainingClient.ts.

// resultsClient answers a client on a fake API with the given routes; the key exchange is answered for it. The live
// channel cannot be reached there, so waits and streams poll.
func resultsClient(t *testing.T, routes map[string][]fakeAnswer) (*fakeAPI, *Client) {
	t.Helper()
	if routes == nil {
		routes = map[string][]fakeAnswer{}
	}
	routes["POST /api/auth/pat/exchange"] = []fakeAnswer{exchangeAnswer("org-1", 60)}
	api := newFakeAPI(t, routes)
	client := newTestClient(t, api)
	t.Cleanup(func() { _ = client.Close() })
	return api, client
}

// resultsSeen answers the calls made to the API but the key exchange and the live channel's, as
// `METHOD /path?query body` with the path after /api.
func resultsSeen(api *fakeAPI, methods ...string) []string {
	var seen []string
	for _, call := range api.allCalls() {
		if strings.HasSuffix(call.path, "/pat/exchange") || strings.Contains(call.path, "negotiate") {
			continue
		}
		if len(methods) > 0 && !containsString(methods, call.method) {
			continue
		}
		line := call.method + " " + strings.TrimPrefix(call.path, "/api")
		if call.query != "" {
			line += "?" + call.query
		}
		if body := strings.TrimSpace(string(call.body)); body != "" {
			line += " " + body
		} else {
			line += " null"
		}
		seen = append(seen, line)
	}
	return seen
}

// resultsRoutes answers the seen lines without their bodies.
func resultsRoutes(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, " ", 3)
		out = append(out, parts[0]+" "+parts[1])
	}
	return out
}

func mustLines(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("calls:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// mustSameJSON fails unless the body holds the same JSON as want.
func mustSameJSON(t *testing.T, body []byte, want string) {
	t.Helper()
	var got, expected any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("body %q: %v", body, err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("body %s, want %s", body, want)
	}
}

func mustRefuse(t *testing.T, err error, words string) {
	t.Helper()
	var refused *InvalidRequestError
	if !errors.As(err, &refused) || !strings.Contains(err.Error(), words) {
		t.Fatalf("want an InvalidRequestError naming %q, got %T %v", words, err, err)
	}
}

// noContentAnswer answers 204 with no body.
func noContentAnswer() fakeAnswer {
	return func(w http.ResponseWriter, _ fakeCall) { w.WriteHeader(http.StatusNoContent) }
}

// fileAnswerWith answers a file of the given type.
func fileAnswerWith(contentType, text string) fakeAnswer {
	return func(w http.ResponseWriter, _ fakeCall) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write([]byte(text))
	}
}

// fastPolls are the short pauses of the tests' waits.
const (
	fastPoll    = time.Millisecond
	fastMaxPoll = 2 * time.Millisecond
)
