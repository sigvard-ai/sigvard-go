package sigvard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sigvard-ai/sigvard-go/inference"
	"github.com/sigvard-ai/sigvard-go/internal/useragent"
)

const testEndpointID = "E1000000-1111-2222-3333-444455556666"
const testEndpointWire = "e1000000111122223333444455556666"

// newInferenceTestClient answers a client of the fake API holding an access token, whose inference hub cannot be
// reached: its waits poll.
func newInferenceTestClient(t *testing.T, api *fakeAPI) *Client {
	t.Helper()
	token := fakeJWT(map[string]any{"orgId": "org-1", "perm": []string{"inference:deploy"}, "exp": time.Now().Add(time.Hour).Unix()})
	client, err := NewClient(WithAccessToken(token), WithBaseURL(api.baseURL()),
		WithHubURLs(map[string]string{string(HubInference): "http://127.0.0.1:1/app/inference/hub"}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func endpointAnswer(status string, extra ...string) fakeAnswer {
	view := map[string]any{"id": "e1", "name": "bot", "slug": "support-bot", "status": status, "runId": "r1"}
	for i := 0; i+1 < len(extra); i += 2 {
		view[extra[i]] = extra[i+1]
	}
	return okAnswer(view)
}

// seen answers each call as "METHOD path?query body", the path under /api.
func seen(api *fakeAPI, withBody bool) []string {
	var lines []string
	for _, call := range api.allCalls() {
		line := call.method + " " + strings.TrimPrefix(call.path, "/api")
		if call.query != "" {
			line += "?" + call.query
		}
		if withBody {
			body := strings.TrimSpace(string(call.body))
			if body == "" {
				body = "null"
			}
			line += " " + body
		}
		lines = append(lines, line)
	}
	return lines
}

func TestInferenceEndpointsCallEachRouteWithItsArguments(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"GET /api/inference/deploys":       {okAnswer([]any{map[string]any{"id": "e1", "status": "Running"}})},
		"GET /api/inference/deploys/pulse": {okAnswer([]any{map[string]any{"deployId": "e1", "requestsLastHour": 3}})},
		"GET /api/inference/deploys/e1":    {endpointAnswer("Stopped")},
		"POST /api/inference/deploys":      {okAnswer("e1")},
		"GET /api/inference/deploys/e1/offers": {okAnswer(map[string]any{"offers": []any{map[string]any{"feasible": true,
			"offer": map[string]any{"id": "o1", "availability": "Ready", "pricePerHour": 0.5, "gpu": "L4"}}}})},
		"POST /api/inference/deploys/e1/start":     {okAnswer(nil)},
		"POST /api/inference/deploys/e1/stop":      {okAnswer(nil)},
		"POST /api/inference/deploys/e1/restart":   {okAnswer(nil)},
		"PATCH /api/inference/deploys/e1/settings": {okAnswer(nil)},
		"POST /api/inference/deploys/e1/adapter":   {okAnswer(nil)},
		"DELETE /api/inference/deploys/e1":         {okAnswer(nil)},
	})
	client := newInferenceTestClient(t, api)
	endpoints := client.Inference.Endpoints
	ctx := testContext(t)

	list, err := endpoints.List(ctx)
	if err != nil || len(list) != 1 || list[0].Status != "Running" {
		t.Fatalf("list %+v, err %v", list, err)
	}
	pulses, err := endpoints.Pulses(ctx)
	if err != nil || len(pulses) != 1 {
		t.Fatalf("pulses %+v, err %v", pulses, err)
	}
	endpoint, err := endpoints.Get(ctx, "e1")
	if err != nil || endpoint.Status != string(EndpointStopped) || endpoint.Slug != "support-bot" {
		t.Fatalf("endpoint %+v, err %v", endpoint, err)
	}
	id, err := endpoints.Create(ctx, CreateDeployRequest{RunID: Ptr("r1"), Checkpoints: []CheckpointRequest{{Step: Ptr(400)}}, Name: Ptr("bot")})
	if err != nil || id != "e1" {
		t.Fatalf("id %q, err %v", id, err)
	}
	offers, err := endpoints.Offers(ctx, "e1", &EndpointOffersQuery{Refresh: true})
	if err != nil || offers.Offers[0].Offer.ID != "o1" || !offers.Offers[0].Feasible || offers.Offers[0].Offer.PricePerHour != 0.5 ||
		!strings.Contains(string(offers.Offers[0].Offer.Raw), `"gpu":"L4"`) {
		t.Fatalf("offers %+v, err %v", offers, err)
	}
	for _, step := range []func() error{
		func() error { return endpoints.Start(ctx, "e1", StartEndpointParams{OfferID: "o1"}) },
		func() error { return endpoints.Stop(ctx, "e1") },
		func() error { return endpoints.Restart(ctx, "e1") },
		func() error { return endpoints.Update(ctx, "e1", DeploySettingsRequest{IdleStopMinutes: Ptr(30)}) },
		func() error { return endpoints.SwapAdapter(ctx, "e1", CheckpointRequest{Step: Ptr(800)}) },
		func() error { return endpoints.Delete(ctx, "e1") },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{
		"GET /inference/deploys null",
		"GET /inference/deploys/pulse null",
		"GET /inference/deploys/e1 null",
		`POST /inference/deploys {"runId":"r1","checkpoints":[{"step":400}],"name":"bot"}`,
		"GET /inference/deploys/e1/offers?refresh=true null",
		`POST /inference/deploys/e1/start {"offerId":"o1"}`,
		"POST /inference/deploys/e1/stop null",
		"POST /inference/deploys/e1/restart null",
		`PATCH /inference/deploys/e1/settings {"idleStopMinutes":30}`,
		`POST /inference/deploys/e1/adapter {"step":800}`,
		"DELETE /inference/deploys/e1 null",
	}
	if got := seen(api, true); !slices.Equal(got, want) {
		t.Fatalf("calls\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, call := range api.allCalls() {
		if !strings.HasPrefix(call.header.Get("Authorization"), "Bearer ey") {
			t.Fatalf("%s carries %q", call.path, call.header.Get("Authorization"))
		}
	}
}

func TestInferenceEndpointsNeverStartWithoutTheOfferTheCallerPicked(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{})
	err := newInferenceTestClient(t, api).Inference.Endpoints.Start(testContext(t), "e1", StartEndpointParams{})
	var invalid *InvalidRequestError
	if !errors.As(err, &invalid) || invalid.OperationID != "StartDeploy" {
		t.Fatalf("err %v", err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestInferenceEndpointsDoNotRepeatAStartWhoseAnswerWasLost(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{"POST /api/inference/deploys/e1/start": {dropAnswer()}})
	err := newInferenceTestClient(t, api).Inference.Endpoints.Start(testContext(t), "e1", StartEndpointParams{OfferID: "o1"})
	var lost *ConnectionError
	if !errors.As(err, &lost) || !lost.MayHaveApplied {
		t.Fatalf("err %#v", err)
	}
	mustLen(t, api.allCalls(), 1, "calls")
}

func TestInferenceEndpointsWaitUntilRunningReadingTheEndpointAsItMoves(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"GET /api/inference/deploys/e1": {endpointAnswer("Created"), endpointAnswer("Starting"), endpointAnswer("Running")},
	})
	var statuses []string
	running, err := newInferenceTestClient(t, api).Inference.Endpoints.WaitFor(testContext(t), "e1", &EndpointWaitOptions{
		OnUpdate:        func(e *DeployView) { statuses = append(statuses, e.Status) },
		MaxPollInterval: 2 * time.Millisecond,
	})
	if err != nil || running.Status != "Running" {
		t.Fatalf("endpoint %+v, err %v", running, err)
	}
	if !slices.Equal(statuses, []string{"Created", "Starting", "Running"}) {
		t.Fatalf("statuses %v", statuses)
	}
	mustLen(t, api.allCalls(), 3, "calls")
}

func TestInferenceEndpointsWaitAnswersUnexpectedStatusErrorCarryingTheFailedEndpoint(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"GET /api/inference/deploys/e1": {endpointAnswer("Starting"), endpointAnswer("Failed", "stopReason", "The model did not load.")},
	})
	_, err := newInferenceTestClient(t, api).Inference.Endpoints.WaitFor(testContext(t), "e1", &EndpointWaitOptions{
		Until: []EndpointStatus{EndpointRunning}, MaxPollInterval: 2 * time.Millisecond})
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) || unexpected.ObjectStatus != "Failed" ||
		unexpected.Object.(*DeployView).StopReason != "The model did not load." {
		t.Fatalf("err %#v", err)
	}
}

func TestInferenceEndpointsWaitForStoppedForAnySettledStatusForAPredicateAndGiveUpAtTheDeadline(t *testing.T) {
	fast := 2 * time.Millisecond
	stopping := newFakeAPI(t, map[string][]fakeAnswer{
		"GET /api/inference/deploys/e1": {endpointAnswer("Running"), endpointAnswer("Stopping"), endpointAnswer("Stopped")}})
	stopped, err := newInferenceTestClient(t, stopping).Inference.Endpoints.WaitFor(testContext(t), "e1",
		&EndpointWaitOptions{Until: []EndpointStatus{EndpointStopped}, MaxPollInterval: fast})
	if err != nil || stopped.Status != "Stopped" {
		t.Fatalf("stopped %+v, err %v", stopped, err)
	}

	failed := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/inference/deploys/e1": {endpointAnswer("Starting"), endpointAnswer("Failed")}})
	settled, err := newInferenceTestClient(t, failed).Inference.Endpoints.WaitFor(testContext(t), "e1",
		&EndpointWaitOptions{UntilTerminal: true, MaxPollInterval: fast})
	if err != nil || settled.Status != "Failed" {
		t.Fatalf("settled %+v, err %v", settled, err)
	}

	named := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/inference/deploys/e1": {endpointAnswer("Created"), endpointAnswer("Starting")}})
	starting, err := newInferenceTestClient(t, named).Inference.Endpoints.WaitFor(testContext(t), "e1", &EndpointWaitOptions{
		UntilFunc: func(e *DeployView) bool { return e.Status != "Created" }, MaxPollInterval: fast})
	if err != nil || starting.Status != "Starting" {
		t.Fatalf("starting %+v, err %v", starting, err)
	}

	stuck := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/inference/deploys/e1": {endpointAnswer("Starting")}})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err = newInferenceTestClient(t, stuck).Inference.Endpoints.WaitFor(ctx, "e1", &EndpointWaitOptions{MaxPollInterval: fast})
	var timeout *TimeoutError
	if !errors.As(err, &timeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err %#v", err)
	}
}

func TestInferenceEndpointsWaitReadsAgainOnEveryPushOfTheEndpointsTopic(t *testing.T) {
	hub := newFakeHub(t)
	var status atomic.Value
	status.Store("Starting")
	api := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/inference/deploys/" + testEndpointID: {func(w http.ResponseWriter, call fakeCall) {
		endpointAnswer(status.Load().(string))(w, call)
	}}})
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubInference: hub}, WithBaseURL(api.baseURL()))
	done := make(chan error, 1)
	go func() {
		endpoint, err := client.Inference.Endpoints.WaitFor(testContext(t), testEndpointID, &EndpointWaitOptions{MaxPollInterval: time.Minute})
		if err == nil && endpoint.Status != "Running" {
			err = fmt.Errorf("status %s", endpoint.Status)
		}
		done <- err
	}()
	eventually(t, "the wait's subscription", func() bool { return hub.count(func() int { return len(hub.subscribes) }) == 1 })
	status.Store("Running")
	hub.push("deploy:"+testEndpointWire+":provisioning", map[string]any{"id": testEndpointID, "status": "Running"})
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the push did not wake the wait")
	}
	if got := hub.count(func() int { return len(hub.subscribes) }); got != 1 {
		t.Fatalf("subscribes %d", got)
	}
}

func TestInferenceKeysJournalAndBenchmarksCallEachRouteAndAnswerTheSecretOnce(t *testing.T) {
	key := map[string]any{"id": "k1", "deployId": "e1", "name": "ci", "preview": "sgv_abcd", "active": true}
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"GET /api/inference/deploys/e1/keys":                        {okAnswer([]any{key})},
		"POST /api/inference/deploys/e1/keys":                       {okAnswer(map[string]any{"key": key, "secret": "sgv_secret"})},
		"DELETE /api/inference/deploys/e1/keys/k1":                  {okAnswer(nil)},
		"GET /api/inference/deploys/e1/requests":                    {okAnswer([]any{map[string]any{"id": "q1", "status": 200}})},
		"GET /api/inference/deploys/e1/telemetry":                   {okAnswer(map[string]any{"deployId": "e1", "requestsToday": 4})},
		"GET /api/inference/deploys/e1/samples":                     {okAnswer([]any{map[string]any{"index": 0, "vramUsedBytes": 1}})},
		"GET /api/inference/deploys/e1/serving-benchmarks/latest":   {okAnswer(map[string]any{"benchmarkId": "b0", "state": "completed"})},
		"POST /api/inference/deploys/e1/serving-benchmarks/b1":      {okAnswer(nil)},
		"GET /api/inference/deploys/e1/serving-benchmarks/b1":       {okAnswer(map[string]any{"benchmarkId": "b1", "state": "pending"}), okAnswer(map[string]any{"benchmarkId": "b1", "state": "completed", "p95Seconds": 1.2})},
		"POST /api/inference/deploys/e1/serving-benchmarks/b1/stop": {okAnswer(nil)},
	})
	client := newInferenceTestClient(t, api)
	ctx := testContext(t)

	keys, err := client.Inference.Keys.List(ctx, "e1")
	if err != nil || len(keys) != 1 {
		t.Fatalf("keys %+v, err %v", keys, err)
	}
	created, err := client.Inference.Keys.Create(ctx, "e1", DeployKeyRequest{Name: Ptr("ci"), Scopes: []string{"chat"}})
	if err != nil || created.Secret != "sgv_secret" {
		t.Fatalf("created %+v, err %v", created, err)
	}
	if err := client.Inference.Keys.Revoke(ctx, "e1", "k1"); err != nil {
		t.Fatal(err)
	}
	requests, err := client.Inference.Requests(ctx, "e1", &InferenceRequestsQuery{Take: 50})
	if err != nil || len(requests) != 1 {
		t.Fatalf("requests %+v, err %v", requests, err)
	}
	telemetry, err := client.Inference.Telemetry(ctx, "e1")
	if err != nil || telemetry.RequestsToday != 4 {
		t.Fatalf("telemetry %+v, err %v", telemetry, err)
	}
	samples, err := client.Inference.Samples(ctx, "e1")
	if err != nil || len(samples) != 1 {
		t.Fatalf("samples %+v, err %v", samples, err)
	}
	latest, err := client.Inference.Benchmarks.Latest(ctx, "e1")
	if err != nil || latest.BenchmarkID != "b0" {
		t.Fatalf("latest %+v, err %v", latest, err)
	}
	started, err := client.Inference.Benchmarks.Start(ctx, "e1", &StartBenchmarkParams{BenchmarkID: "b1"})
	if err != nil || started != "b1" {
		t.Fatalf("started %q, err %v", started, err)
	}
	finished, err := client.Inference.Benchmarks.WaitFor(ctx, "e1", "b1", &BenchmarkWaitOptions{MaxPollInterval: 2 * time.Millisecond})
	if err != nil || finished.P95Seconds == nil || *finished.P95Seconds != 1.2 {
		t.Fatalf("finished %+v, err %v", finished, err)
	}
	if err := client.Inference.Benchmarks.Stop(ctx, "e1", "b1"); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"GET /inference/deploys/e1/keys",
		"POST /inference/deploys/e1/keys",
		"DELETE /inference/deploys/e1/keys/k1",
		"GET /inference/deploys/e1/requests?take=50",
		"GET /inference/deploys/e1/telemetry",
		"GET /inference/deploys/e1/samples",
		"GET /inference/deploys/e1/serving-benchmarks/latest",
		"POST /inference/deploys/e1/serving-benchmarks/b1",
		"GET /inference/deploys/e1/serving-benchmarks/b1",
		"GET /inference/deploys/e1/serving-benchmarks/b1",
		"POST /inference/deploys/e1/serving-benchmarks/b1/stop",
	}
	if got := seen(api, false); !slices.Equal(got, want) {
		t.Fatalf("calls\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if body := string(api.callsTo("/e1/keys")[1].body); strings.TrimSpace(body) != `{"name":"ci","scopes":["chat"]}` {
		t.Fatalf("key body %s", body)
	}
}

func TestInferenceBenchmarksWaitAnswersUnexpectedStatusErrorWhenUnavailable(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/inference/deploys/e1/serving-benchmarks/b1": {
		okAnswer(map[string]any{"benchmarkId": "b1", "state": "pending"}),
		okAnswer(map[string]any{"benchmarkId": "b1", "state": "unavailable", "reason": "The endpoint stopped."})}})
	_, err := newInferenceTestClient(t, api).Inference.Benchmarks.WaitFor(testContext(t), "e1", "b1",
		&BenchmarkWaitOptions{MaxPollInterval: 2 * time.Millisecond})
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) || unexpected.ObjectStatus != "unavailable" {
		t.Fatalf("err %#v", err)
	}
}

func TestInferenceBenchmarksGiveANewBenchmarkAnIdOfItsOwn(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{})
	api.routes = nil
	api.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		api.calls = append(api.calls, fakeCall{method: r.Method, path: r.URL.Path})
		api.mu.Unlock()
		okAnswer(nil)(w, fakeCall{})
	})
	id, err := newInferenceTestClient(t, api).Inference.Benchmarks.Start(testContext(t), "e1", nil)
	if err != nil || !regexp.MustCompile(`^[0-9a-f-]{36}$`).MatchString(id) {
		t.Fatalf("id %q, err %v", id, err)
	}
	if got := seen(api, false); !slices.Equal(got, []string{"POST /inference/deploys/e1/serving-benchmarks/" + id}) {
		t.Fatalf("calls %v", got)
	}
}

func TestIsEndpointSettledTakesRunningStoppedAndFailed(t *testing.T) {
	for status, want := range map[string]bool{"Running": true, "Stopped": true, "Failed": true, "Created": false,
		"Starting": false, "Stopping": false, "": false, "Paused": false} {
		if IsEndpointSettled(status) != want || IsEndpointSettled(EndpointStatus(status)) != want {
			t.Fatalf("%q", status)
		}
	}
}

func TestInferenceClientAnswersAnEndpointsClientNeverWithThePersonalKey(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{})
	client := newInferenceTestClient(t, api)

	endpoint, err := client.Inference.Client("sgv_endpointkey")
	if err != nil {
		t.Fatal(err)
	}
	if options := endpoint.OpenAIOptions(); options.BaseURL != "https://inference.sigvard.ai/api/v1" || options.APIKey != "sgv_endpointkey" {
		t.Fatalf("options %s", options)
	}
	_, err = client.Inference.Client(testKey)
	var invalid *InvalidRequestError
	if !errors.As(err, &invalid) || strings.Contains(fmt.Sprintf("%v %+v", err, err), "abc_secret") {
		t.Fatalf("err %v", err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestInferenceClientAnswersThisPackagesErrorClassesWithTheInferenceErrorAsCause(t *testing.T) {
	var calls atomic.Int32
	var clientHeader atomic.Value
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		clientHeader.Store(r.Header.Get("X-Sigvard-Client") + "|" + r.Header.Get("User-Agent"))
		w.Header().Set("X-Sigvard-Request", "req-1")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v1/models":
			w.WriteHeader(404)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "No such model.", "type": "invalid_request_error", "code": "model_not_found"}})
		case n < 100:
			w.Header().Set("Retry-After", "0.001")
			w.WriteHeader(429)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "Too many calls.", "type": "rate_limit_error", "code": "rate_limited"}})
		}
	}))
	t.Cleanup(host.Close)
	client := newInferenceTestClient(t, newFakeAPI(t, map[string][]fakeAnswer{}))
	endpoint, err := client.Inference.Client("sgv_endpoint_secret", inference.WithBaseURL(host.URL+"/v1"), inference.WithMaxRetries(1))
	if err != nil {
		t.Fatal(err)
	}

	_, err = endpoint.Chat.Completions.Create(testContext(t), inference.ChatCompletionCreateParams{Model: "m",
		Messages: []inference.ChatMessage{{Role: "user", Content: "Hi"}}})
	var limited *RateLimitError
	var failure *inference.Error
	if !errors.As(err, &limited) || limited.RetryAfter != time.Millisecond || limited.Code != "rate_limited" || limited.Status != 429 ||
		limited.RequestID != "req-1" || limited.OperationID != "ChatCompletions" || !errors.As(err, &failure) || calls.Load() != 2 {
		t.Fatalf("err %#v, calls %d", err, calls.Load())
	}
	_, err = endpoint.Models.List(testContext(t))
	var notFound *NotFoundError
	if !errors.As(err, &notFound) || notFound.Code != "model_not_found" {
		t.Fatalf("err %#v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = endpoint.Models.List(ctx); !errors.As(err, new(*CanceledError)) || !errors.Is(err, context.Canceled) {
		t.Fatalf("err %#v", err)
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", err, notFound, limited), "sgv_endpoint_secret") {
		t.Fatal("the key is in an error")
	}
	want := "sigvard-go/" + Version + "|" + useragent.Build(Version)
	if got := clientHeader.Load().(string); got != want {
		t.Fatalf("headers %q", got)
	}
}
