package sigvard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// testTransport is a transport over the fake API whose waits are recorded, not slept.
type testTransport struct {
	t     *transport
	api   *fakeAPI
	mu    sync.Mutex
	waits []time.Duration
}

func newTestTransport(t *testing.T, routes map[string][]fakeAnswer, timeout time.Duration) *testTransport {
	t.Helper()
	api := newFakeAPI(t, routes)
	tt := &testTransport{api: api}
	tt.t = &transport{config: transportConfig{
		baseURL:    api.baseURL(),
		httpClient: &http.Client{},
		timeout:    timeout,
		maxRetries: 2,
		headers:    map[string]string{},
		session:    newSession(fakeJWT(map[string]any{"orgId": "o"}), nil, nil),
		sleep: func(ctx context.Context, d time.Duration) error {
			tt.mu.Lock()
			tt.waits = append(tt.waits, d)
			tt.mu.Unlock()
			return ctx.Err()
		},
		random: func() float64 { return 0.5 },
	}}
	return tt
}

func call(method, path string, retry retryMode) transportRequest {
	return transportRequest{method: method, path: path, auth: authAccessToken, retry: retry, operationID: "Op",
		answer: AnswerEnvelope}
}

func TestTransportRetriesAReadOn5xxAndALostConnectionWithGrowingWaits(t *testing.T) {
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"GET /api/runs": {jsonAnswer(503, map[string]any{}), dropAnswer(), okAnswer([]int{1})},
	}, time.Minute)
	var out []int

	if err := tt.t.send(context.Background(), call("GET", "/api/runs", retryRead), requestConfig{}, &out); err != nil {
		t.Fatal(err)
	}

	mustLen(t, out, 1, "answer")
	mustLen(t, tt.waits, 2, "waits")
	mustEqual(t, tt.waits[0], 375*time.Millisecond, "first wait")
	mustEqual(t, tt.waits[1], 750*time.Millisecond, "second wait")
}

func TestTransportWaitsRetryAfterOn429ForAnyCallThenAnswersRateLimitError(t *testing.T) {
	limited := refusedAnswer("RATE_LIMITED:key", 429, 429, "Retry-After", "7")
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"POST /api/runs/x/pause": {limited, okAnswer(nil)},
		"GET /api/runs":          {limited},
	}, time.Minute)
	ctx := context.Background()

	if err := tt.t.send(ctx, call("POST", "/api/runs/x/pause", retryOnce), requestConfig{}, nil); err != nil {
		t.Fatal(err)
	}
	mustLen(t, tt.waits, 1, "waits of the write")
	mustEqual(t, tt.waits[0], 7*time.Second, "Retry-After")

	err := tt.t.send(ctx, call("GET", "/api/runs", retryRead), requestConfig{}, nil)
	var limit *RateLimitError
	if !errors.As(err, &limit) {
		t.Fatalf("got %T %v", err, err)
	}
	mustEqual(t, limit.Limit, "key", "limit")
	mustEqual(t, limit.RetryAfter, 7*time.Second, "retry after")
	mustEqual(t, limit.Status, 429, "status")
}

func TestTransportCapsRetryAfterAtSixtySeconds(t *testing.T) {
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"GET /api/runs": {refusedAnswer("RATE_LIMITED:organization", 429, 429, "Retry-After", "3600"), okAnswer(nil)},
	}, time.Minute)

	if err := tt.t.send(context.Background(), call("GET", "/api/runs", retryRead), requestConfig{}, nil); err != nil {
		t.Fatal(err)
	}

	mustEqual(t, tt.waits[0], 60*time.Second, "capped wait")
}

func TestTransportNeverRepeatsAPlainWriteAndSaysItMayHaveBeenApplied(t *testing.T) {
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"POST /api/runs/x/pause": {dropAnswer()},
		"POST /api/runs/y/pause": {jsonAnswer(502, map[string]any{})},
	}, time.Minute)
	ctx := context.Background()

	err := tt.t.send(ctx, call("POST", "/api/runs/x/pause", retryOnce), requestConfig{}, nil)
	var lost *ConnectionError
	if !errors.As(err, &lost) || !lost.MayHaveApplied {
		t.Fatalf("got %T %v", err, err)
	}
	err = tt.t.send(ctx, call("POST", "/api/runs/y/pause", retryOnce), requestConfig{}, nil)
	var server *ServerError
	if !errors.As(err, &server) {
		t.Fatalf("got %T %v", err, err)
	}
	mustLen(t, tt.api.allCalls(), 2, "calls")
	mustLen(t, tt.waits, 0, "waits")
}

func TestTransportRepeatsAnIdempotentWriteWithTheSameBodyAndHeaders(t *testing.T) {
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"POST /api/runs/x/queue": {jsonAnswer(500, map[string]any{}), okAnswer(nil)},
	}, time.Minute)
	request := call("POST", "/api/runs/x/queue", retryIdempotent)
	request.header = map[string]string{"Idempotency-Key": "k1"}
	request.body = map[string]any{"a": 1}
	request.bodyKind = BodyJSON

	if err := tt.t.send(context.Background(), request, requestConfig{}, nil); err != nil {
		t.Fatal(err)
	}

	calls := tt.api.allCalls()
	mustLen(t, calls, 2, "calls")
	for _, c := range calls {
		mustEqual(t, c.header.Get("Idempotency-Key"), "k1", "key")
		mustEqual(t, string(c.body), `{"a":1}`, "body")
		mustEqual(t, c.header.Get("Content-Type"), "application/json", "content type")
	}
}

func TestTransportSendsABinaryBodyAgainOnARetry(t *testing.T) {
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"PUT /api/parts/1": {jsonAnswer(503, map[string]any{}), okAnswer(nil)},
		"PUT /api/parts/2": {jsonAnswer(503, map[string]any{}), okAnswer(nil)},
	}, time.Minute)
	ctx := context.Background()
	seekable := call("PUT", "/api/parts/1", retryIdempotent)
	reader := bytes.NewReader([]byte("xxpart"))
	_, _ = reader.Seek(2, io.SeekStart)
	seekable.body, seekable.bodyKind = reader, BodyBinary
	plain := call("PUT", "/api/parts/2", retryIdempotent)
	plain.body, plain.bodyKind = io.MultiReader(strings.NewReader("pa"), strings.NewReader("rt")), BodyBinary

	for _, request := range []transportRequest{seekable, plain} {
		if err := tt.t.send(ctx, request, requestConfig{}, nil); err != nil {
			t.Fatal(err)
		}
	}

	for _, c := range tt.api.allCalls() {
		mustEqual(t, string(c.body), "part", "body of "+c.path)
		mustEqual(t, c.header.Get("Content-Type"), "application/octet-stream", "content type")
	}
	mustLen(t, tt.api.allCalls(), 4, "calls")
}

func TestTransportTimesAnAttemptOut(t *testing.T) {
	release := make(chan struct{})
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"GET /api/runs": {func(w http.ResponseWriter, _ fakeCall) {
			select {
			case <-release:
			case <-time.After(5 * time.Second):
			}
		}},
	}, 20*time.Millisecond)
	t.Cleanup(func() { close(release) })

	err := tt.t.send(context.Background(), call("GET", "/api/runs", retryOnce), requestConfig{}, nil)

	var timeout *TimeoutError
	if !errors.As(err, &timeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %T %v", err, err)
	}
	mustEqual(t, timeout.MayHaveApplied, false, "a GET is not a write")
}

func TestTransportStopsAtTheCallersContextWithoutRetrying(t *testing.T) {
	tt := newTestTransport(t, map[string][]fakeAnswer{"GET /api/runs": {okAnswer([]int{})}}, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := tt.t.send(ctx, call("GET", "/api/runs", retryRead), requestConfig{}, nil)

	var canceled *CanceledError
	if !errors.As(err, &canceled) || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %T %v", err, err)
	}
	if len(tt.api.allCalls()) > 1 {
		t.Fatal("the call was repeated")
	}
}

func TestTransportStopsAtTheCallersDeadlineWithTimeoutError(t *testing.T) {
	release := make(chan struct{})
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"GET /api/runs": {func(w http.ResponseWriter, _ fakeCall) {
			select {
			case <-release:
			case <-time.After(5 * time.Second):
			}
		}},
	}, time.Minute)
	t.Cleanup(func() { close(release) })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := tt.t.send(ctx, call("GET", "/api/runs", retryRead), requestConfig{}, nil)

	var timeout *TimeoutError
	if !errors.As(err, &timeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %T %v", err, err)
	}
	mustLen(t, tt.api.allCalls(), 1, "calls")
}

func TestTransportAnswersAFileRawJSONAndAnEmptyBody(t *testing.T) {
	tt := newTestTransport(t, map[string][]fakeAnswer{
		"GET /api/a.pdf": {func(w http.ResponseWriter, _ fakeCall) {
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF"))
		}},
		"GET /api/doc":   {jsonAnswer(200, map[string]any{"stages": []any{}})},
		"DELETE /api/x":  {func(w http.ResponseWriter, _ fakeCall) { w.WriteHeader(204) }},
		"GET /api/text":  {func(w http.ResponseWriter, _ fakeCall) { _, _ = w.Write([]byte("plain words")) }},
		"GET /api/wrong": {okAnswer("not a number")},
	}, time.Minute)
	ctx := context.Background()

	fileCall := call("GET", "/api/a.pdf", retryRead)
	fileCall.answer = AnswerFile
	var file io.ReadCloser
	if err := tt.t.send(ctx, fileCall, requestConfig{}, &file); err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(file)
	_ = file.Close()
	mustEqual(t, string(data), "%PDF", "file")

	var doc map[string]json.RawMessage
	if err := tt.t.send(ctx, call("GET", "/api/doc", retryRead), requestConfig{}, &doc); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, string(doc["stages"]), "[]", "raw JSON")

	var nothing map[string]any
	if err := tt.t.send(ctx, call("DELETE", "/api/x", retryOnce), requestConfig{}, &nothing); err != nil || nothing != nil {
		t.Fatalf("204: %v %v", nothing, err)
	}

	var text string
	if err := tt.t.send(ctx, call("GET", "/api/text", retryRead), requestConfig{}, &text); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, text, "plain words", "text")

	var number int
	err := tt.t.send(ctx, call("GET", "/api/wrong", retryRead), requestConfig{}, &number)
	var failure Error
	if !errors.As(err, &failure) || failure.Info().OperationID != "Op" {
		t.Fatalf("an unreadable answer: %T %v", err, err)
	}
}

func TestTransportMapsEveryFailedAnswerToItsClass(t *testing.T) {
	cases := []struct {
		answer fakeAnswer
		check  func(error) bool
	}{
		{jsonAnswer(404, map[string]any{"title": "Not Found"}), func(err error) bool { var e *NotFoundError; return errors.As(err, &e) && e.Message == "Not Found" }},
		{jsonAnswer(400, map[string]any{"title": "One or more validation errors occurred."}), func(err error) bool { var e *InvalidRequestError; return errors.As(err, &e) }},
		{refusedAnswer("DATASET_NAME_TAKEN: The name is taken.", 409, 400), func(err error) bool { var e *RefusedError; return errors.As(err, &e) && e.Code == "DATASET_NAME_TAKEN" }},
		{jsonAnswer(401, map[string]any{}), func(err error) bool { var e *AuthenticationError; return errors.As(err, &e) }},
		{func(w http.ResponseWriter, _ fakeCall) { w.WriteHeader(500) }, func(err error) bool {
			var e *ServerError
			return errors.As(err, &e) && e.Message == "The API answered 500."
		}},
	}
	for i, c := range cases {
		tt := newTestTransport(t, map[string][]fakeAnswer{"POST /api/x": {c.answer}}, time.Minute)
		request := call("POST", "/api/x", retryOnce)
		request.auth = authNone
		if err := tt.t.send(context.Background(), request, requestConfig{}, nil); !c.check(err) {
			t.Fatalf("case %d: got %T %v", i, err, err)
		}
	}
}

func TestTransportBuildsAddressesUnderAnyBaseURL(t *testing.T) {
	tr := &transport{config: transportConfig{baseURL: "https://tuning.sigvard.ai/api/"}}

	mustEqual(t, tr.url("/api/runs/a%20b", map[string]any{"tags": []string{"x", "y"}, "none": nil, "on": true, "n": 2.5}),
		"https://tuning.sigvard.ai/api/runs/a%20b?n=2.5&on=true&tags=x&tags=y", "address")
	mustEqual(t, tr.url("/api", nil), "https://tuning.sigvard.ai/api", "the root")
}

func TestSessionSharesOneRenewalAmongConcurrentCalls(t *testing.T) {
	var mu sync.Mutex
	exchanges := 0
	gate := make(chan struct{})
	s := newSession("", func(context.Context) (accessToken, error) {
		<-gate
		mu.Lock()
		defer mu.Unlock()
		exchanges++
		return accessToken{token: "t" + string(rune('0'+exchanges)), expiresAt: time.Now().Add(time.Hour)}, nil
	}, nil)
	var wg sync.WaitGroup
	tokens := make([]string, 3)
	for i := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tokens[i], _ = s.token(context.Background())
		}()
	}
	time.Sleep(20 * time.Millisecond)
	close(gate)
	wg.Wait()

	for _, token := range tokens {
		mustEqual(t, token, "t1", "token")
	}
	mustEqual(t, exchanges, 1, "exchanges")
}

func TestSessionRenewsWithinFiveMinutesOfTheEndAndAfterARefusal(t *testing.T) {
	start := time.Now()
	now := start
	exchanges := 0
	s := newSession("", func(context.Context) (accessToken, error) {
		exchanges++
		return accessToken{token: "t" + string(rune('0'+exchanges)), expiresAt: now.Add(time.Hour)}, nil
	}, nil)
	s.now = func() time.Time { return now }
	ctx := context.Background()

	token, _ := s.token(ctx)
	mustEqual(t, token, "t1", "first")
	now = start.Add(54 * time.Minute)
	token, _ = s.token(ctx)
	mustEqual(t, token, "t1", "54 minutes on")
	now = start.Add(56 * time.Minute)
	token, _ = s.token(ctx)
	mustEqual(t, token, "t2", "56 minutes on")
	mustEqual(t, s.invalidate("t2"), true, "can renew")
	token, _ = s.token(ctx)
	mustEqual(t, token, "t3", "after a refusal")
}

func TestSessionKeepsAGivenTokenAndSaysItCannotRenewIt(t *testing.T) {
	s := newSession("given", nil, nil)

	token, err := s.token(context.Background())

	mustEqual(t, token, "given", "token")
	mustEqual(t, err, nil, "error")
	mustEqual(t, s.invalidate("given"), false, "can renew")
	_, err = s.token(context.Background())
	var unauthenticated *AuthenticationError
	if !errors.As(err, &unauthenticated) {
		t.Fatalf("a forgotten given token: %T %v", err, err)
	}
}

func TestSessionWaiterStopsAtItsContextWhileTheRenewalGoesOn(t *testing.T) {
	gate := make(chan struct{})
	s := newSession("", func(context.Context) (accessToken, error) {
		<-gate
		return accessToken{token: "t1"}, nil
	}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := s.token(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	close(gate)
	token, err := s.token(context.Background())
	if err != nil || token != "t1" {
		t.Fatalf("the shared renewal: %q %v", token, err)
	}
}

func TestDecodeClaimsReadsTheOrganizationPermissionsAndExpiry(t *testing.T) {
	claims := decodeClaims(fakeJWT(map[string]any{"orgId": "o1", "perm": "runs:read, datasets:write", "exp": 1700000000}))

	mustEqual(t, claims.OrganizationID, "o1", "organization")
	mustLen(t, claims.Permissions, 2, "permissions")
	mustEqual(t, claims.Permissions[1], "datasets:write", "permission")
	mustEqual(t, claims.ExpiresAt.Unix(), int64(1700000000), "expiry")
	mustLen(t, decodeClaims("not a token").Permissions, 0, "unreadable")
}

func TestReadEnvelopeNeedsABooleanIsSuccessAndAResultCode(t *testing.T) {
	if _, ok := readEnvelope([]byte(`{"isSuccess":null,"resultCode":0}`)); ok {
		t.Fatal("a null isSuccess is an envelope")
	}
	if _, ok := readEnvelope([]byte(`{"isSuccess":true}`)); ok {
		t.Fatal("no resultCode is an envelope")
	}
	envelope, ok := readEnvelope([]byte(`{"isSuccess":false,"resultCode":7,"message":null,"data":null}`))
	if !ok || envelope.IsSuccess || *envelope.ResultCode != 7 || envelope.message() != "" {
		t.Fatalf("got %+v", envelope)
	}
}

func TestSplitCodeSplitsTheCodeFromTheSentence(t *testing.T) {
	code, rest := splitCode("RUN_PLAN_OVER_BALANCE: The balance does not cover the plan.")
	mustEqual(t, code, "RUN_PLAN_OVER_BALANCE", "code")
	mustEqual(t, rest, "The balance does not cover the plan.", "rest")
	code, rest = splitCode("RATE_LIMITED:key")
	mustEqual(t, code+"|"+rest, "RATE_LIMITED|key", "rate limit")
	code, rest = splitCode("Something went wrong.")
	mustEqual(t, code+"|"+rest, "|Something went wrong.", "no code")
}
