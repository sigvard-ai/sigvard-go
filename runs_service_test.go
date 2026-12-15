package sigvard

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The Go form of the TypeScript SDK's test/training.test.ts (its planner and runs parts) and
// test/plannerRequirements.test.ts (roadmap item F50.5).

// runsFast are a wait's pauses in the tests.
const runsFast = time.Millisecond

// runsClient answers a client on a fake API, with fake runs and requirements hubs that confirm every topic and push
// nothing unless told to, so waits read at their longest pause and streams follow; closed when the test ends.
func runsClient(t *testing.T, routes map[string][]fakeAnswer) (*fakeAPI, map[LiveHub]*fakeHub, *Client) {
	t.Helper()
	api := newFakeAPI(t, routes)
	hubs := map[LiveHub]*fakeHub{HubRuns: newFakeHub(t), HubRequirements: newFakeHub(t)}
	client := newLiveClient(t, hubs, WithBaseURL(api.baseURL()))
	return api, hubs, client
}

// runsSeen answers the calls made to the API, as `METHOD /path?query body`, the query sorted and the body as compact
// JSON with sorted keys (null for none).
func runsSeen(t *testing.T, api *fakeAPI) []string {
	t.Helper()
	var seen []string
	for _, call := range api.allCalls() {
		if !strings.HasPrefix(call.path, "/api/") {
			continue
		}
		line := call.method + " " + strings.TrimPrefix(call.path, "/api")
		if query, _ := url.ParseQuery(call.query); len(query) > 0 {
			line += "?" + query.Encode()
		}
		seen = append(seen, line+" "+runsCanonicalJSON(t, call.body))
	}
	return seen
}

// runsCanonicalJSON answers JSON as compact JSON with sorted keys; null for none.
func runsCanonicalJSON(t *testing.T, data []byte) string {
	t.Helper()
	if len(bytes.TrimSpace(data)) == 0 {
		return "null"
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("body %q: %v", data, err)
	}
	out, _ := json.Marshal(value)
	return string(out)
}

// runsMustSee fails unless the API saw exactly the calls want, given as `METHOD /path?query body`.
func runsMustSee(t *testing.T, api *fakeAPI, want ...string) {
	t.Helper()
	got := runsSeen(t, api)
	for i := range want {
		method, rest, _ := strings.Cut(want[i], " ")
		target, body, _ := strings.Cut(rest, " ")
		if path, query, ok := strings.Cut(target, "?"); ok {
			values, _ := url.ParseQuery(query)
			target = path + "?" + values.Encode()
		}
		want[i] = method + " " + target + " " + runsCanonicalJSON(t, []byte(body))
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("calls:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// runsDraft is the draft the tests read.
func runsDraft(version int) map[string]any {
	return map[string]any{"id": "d1", "version": version, "stamp": "st-7", "config": map[string]any{"epochs": 1}}
}

func TestRunsDraftIsReadBeforeItIsWrittenAndWrittenOverTheVersionRead(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{
		"POST /api/runs/draft":                 {okAnswer(runsDraft(7))},
		"PUT /api/runs/d1/draft":               {okAnswer(runsDraft(8))},
		"POST /api/runs/d1/draft/requirements": {okAnswer(runsDraft(9))},
		"POST /api/runs/d1/draft/clear":        {okAnswer(runsDraft(10))},
	})
	ctx := testContext(t)
	updated, err := client.Runs.Draft.Update(ctx, EditRunDraftRequest{DatasetID: Ptr("ds1"), HfRepoID: Ptr("org/model")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, updated.Version, 8, "version after the update")
	if _, err := client.Runs.Draft.AdoptRequirements(ctx, "rq1", updated); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Runs.Draft.Clear(ctx, nil); err != nil {
		t.Fatal(err)
	}
	runsMustSee(t, api,
		"POST /runs/draft null",
		`PUT /runs/d1/draft {"datasetId":"ds1","hfRepoId":"org/model","baseVersion":7}`,
		`POST /runs/d1/draft/requirements {"requirementsId":"rq1","baseVersion":8}`,
		"POST /runs/draft null",
		`POST /runs/d1/draft/clear {"baseVersion":7}`,
	)
}

func TestRunsLaunchSendsBothLimitsTheDraftStampAndAnIdempotencyKeyItAnswers(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{"POST /api/runs/d1/queue": {okAnswer(nil)}})
	ctx := testContext(t)
	draft := RunDraftView{ID: "d1", Version: 7, Stamp: "st-7"}
	launched, err := client.Runs.Launch(ctx, draft.ID, LaunchParams{OfferID: "o1", SpendCapUsd: 20, MaxDurationMinutes: 180,
		DraftStamp: draft.Stamp, Queue: QueueRunRequest{StopOnStall: Ptr(true)}})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, launched.ID, "d1", "run id")
	if launched.IdempotencyKey == "" {
		t.Fatal("no idempotency key answered")
	}
	call := api.allCalls()[0]
	mustEqual(t, call.header.Get("Idempotency-Key"), launched.IdempotencyKey, "idempotency key sent")
	mustEqual(t, runsCanonicalJSON(t, call.body),
		runsCanonicalJSON(t, []byte(`{"offerId":"o1","spendCapUsd":20,"maxDurationMinutes":180,"stopOnStall":true,"draftStamp":"st-7"}`)), "body")

	again, err := client.Runs.Launch(ctx, "d1", LaunchParams{OfferID: "o1", SpendCapUsd: 20, MaxDurationMinutes: 180}, WithIdempotencyKey("k-1"))
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, again.IdempotencyKey, "k-1", "the caller's key answered")
	mustEqual(t, api.allCalls()[1].header.Get("Idempotency-Key"), "k-1", "the caller's key sent")
	if strings.Contains(string(api.allCalls()[1].body), "draftStamp") {
		t.Fatalf("a stamp was sent without one given: %s", api.allCalls()[1].body)
	}
}

func TestRunsLaunchSendsTheSameIdempotencyKeyAgainWhenTheAnswerIsLost(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{"POST /api/runs/d1/queue": {dropAnswer(), okAnswer(nil)}})
	launched, err := client.Runs.Launch(testContext(t), "d1", LaunchParams{OfferID: "o1", SpendCapUsd: 5, MaxDurationMinutes: 30},
		WithRequestMaxRetries(1))
	if err != nil {
		t.Fatal(err)
	}
	calls := api.callsTo("/runs/d1/queue")
	mustLen(t, calls, 2, "attempts")
	for _, call := range calls {
		mustEqual(t, call.header.Get("Idempotency-Key"), launched.IdempotencyKey, "key of every attempt")
	}
}

func TestRunsRefusesALaunchARelaunchOrATrialWithoutItsLimitsBeforeAnythingIsSent(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{})
	ctx := testContext(t)
	refused := func(err error, field string) {
		t.Helper()
		var invalid *InvalidRequestError
		if !errors.As(err, &invalid) || !strings.Contains(err.Error(), field) {
			t.Fatalf("want an InvalidRequestError naming %s, got %T %v", field, err, err)
		}
	}
	_, err := client.Runs.Launch(ctx, "d1", LaunchParams{OfferID: "o1", MaxDurationMinutes: 60})
	refused(err, "spendCapUsd")
	_, err = client.Runs.Launch(ctx, "d1", LaunchParams{SpendCapUsd: 5, MaxDurationMinutes: 60})
	refused(err, "offerId")
	_, err = client.Runs.Relaunch(ctx, "r1", RelaunchParams{SpendCapUsd: 5})
	refused(err, "maxDurationMinutes")
	refused(client.Runs.Trials.Continue(ctx, "r1", ContinueTrialParams{}), "spendCapUsd")
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestRunsRelaunchesWithItsLimitsAndCallsTheControlsOnTheirRoutes(t *testing.T) {
	routes := map[string][]fakeAnswer{}
	for _, route := range []string{"POST /api/runs/r1/relaunch", "POST /api/runs/r1/pause", "POST /api/runs/r1/resume",
		"POST /api/runs/r1/cancel", "POST /api/runs/r1/save-now", "POST /api/runs/r1/evaluate-now",
		"PUT /api/runs/r1/time-limit", "PUT /api/runs/r1/name", "PUT /api/runs/r1/notes", "DELETE /api/runs/r1",
		"POST /api/runs/r1/trial-run/continue"} {
		routes[route] = []fakeAnswer{okAnswer(nil)}
	}
	api, _, client := runsClient(t, routes)
	ctx := testContext(t)
	relaunched, err := client.Runs.Relaunch(ctx, "r1", RelaunchParams{SpendCapUsd: 9, MaxDurationMinutes: 45,
		Relaunch: RelaunchRunRequest{RollbackBeforeStep: Ptr(300)}})
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		client.Runs.Pause(ctx, "r1"),
		client.Runs.Resume(ctx, "r1"),
		client.Runs.Cancel(ctx, "r1"),
		client.Runs.SaveNow(ctx, "r1"),
		client.Runs.EvaluateNow(ctx, "r1"),
		client.Runs.SetTimeLimit(ctx, "r1", 240),
		client.Runs.Rename(ctx, "r1", "v2"),
		client.Runs.Notes(ctx, "r1", AnnotateRunRequest{Tags: []RunTag{"baseline"}}),
		client.Runs.Delete(ctx, "r1"),
		client.Runs.Trials.Continue(ctx, "r1", ContinueTrialParams{SpendCapUsd: 12}),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	mustEqual(t, api.allCalls()[0].header.Get("Idempotency-Key"), relaunched.IdempotencyKey, "relaunch key")
	runsMustSee(t, api,
		`POST /runs/r1/relaunch {"spendCapUsd":9,"maxDurationMinutes":45,"rollbackBeforeStep":300}`,
		"POST /runs/r1/pause null",
		"POST /runs/r1/resume null",
		"POST /runs/r1/cancel null",
		"POST /runs/r1/save-now null",
		"POST /runs/r1/evaluate-now null",
		`PUT /runs/r1/time-limit {"maxDurationMinutes":240}`,
		`PUT /runs/r1/name {"name":"v2"}`,
		`PUT /runs/r1/notes {"tags":["baseline"]}`,
		"DELETE /runs/r1 null",
		`POST /runs/r1/trial-run/continue {"spendCapUsd":12}`,
	)
}

func TestRunsPagesTheCatalogueByItsOffset(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/page": {
			okAnswer(map[string]any{"items": []any{map[string]any{"name": "a"}, map[string]any{"name": "b"}}, "total": 3, "next": 2}),
			okAnswer(map[string]any{"items": []any{map[string]any{"name": "c"}}, "total": 3, "next": nil}),
		},
	})
	rows, err := Collect(client.Runs.Page(&ListRunCatalogPageParams{Tab: Ptr("all"), Limit: Ptr(2)}).All(testContext(t)), 0)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, row := range rows {
		names = append(names, row.Name)
	}
	mustEqual(t, strings.Join(names, ","), "a,b,c", "names")
	runsMustSee(t, api, "GET /runs/page?tab=all&limit=2 null", "GET /runs/page?tab=all&limit=2&offset=2 null")
}

func TestRunsWaitForAnswersTheRunOnceCompletedAndTheFailureWhenItFailed(t *testing.T) {
	failure := map[string]any{"code": "OOM", "message": "Out of card memory."}
	_, _, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/r1": {okAnswer(map[string]any{"id": "r1", "status": "queued"}),
			okAnswer(map[string]any{"id": "r1", "status": "running"}), okAnswer(map[string]any{"id": "r1", "status": "completed"})},
		"GET /api/runs/r2": {okAnswer(map[string]any{"id": "r2", "status": "running"}),
			okAnswer(map[string]any{"id": "r2", "status": "failed", "failure": failure})},
	})
	ctx := testContext(t)
	var statuses []string
	done, err := client.Runs.WaitFor(ctx, "r1", &RunWaitOptions{PollInterval: runsFast, MaxPollInterval: runsFast,
		OnUpdate: func(run *RunDetailView) { statuses = append(statuses, string(run.Status)) }})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, done.Status, RunStatusCompleted, "status")
	mustEqual(t, strings.Join(statuses, ","), "queued,running,completed", "statuses seen")

	_, err = client.Runs.WaitFor(ctx, "r2", &RunWaitOptions{PollInterval: runsFast, MaxPollInterval: runsFast})
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) {
		t.Fatalf("want UnexpectedStatusError, got %T %v", err, err)
	}
	run, _ := unexpected.Object.(*RunDetailView)
	if run == nil || run.Status != RunStatusFailed || run.Failure == nil || run.Failure.Code != "OOM" {
		t.Fatalf("the error carries %#v", unexpected.Object)
	}
	mustEqual(t, unexpected.ObjectStatus, "failed", "status of the error")
}

func TestRunsWaitForWaitsForAStatusAListOrAnyEnd(t *testing.T) {
	_, _, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/r1": {okAnswer(map[string]any{"id": "r1", "status": "running"}), okAnswer(map[string]any{"id": "r1", "status": "stopped"})},
	})
	ctx := testContext(t)
	running, err := client.Runs.WaitFor(ctx, "r1", &RunWaitOptions{Until: []RunStatus{RunStatusRunning}, MaxPollInterval: runsFast})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, running.Status, RunStatusRunning, "status waited for")
	ended, err := client.Runs.WaitFor(ctx, "r1", &RunWaitOptions{Until: []RunStatus{Terminal}, MaxPollInterval: runsFast})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, ended.Status, RunStatusStopped, "any end")
	byFunc, err := client.Runs.WaitFor(ctx, "r1", &RunWaitOptions{UntilFunc: func(run *RunDetailView) bool { return run.Status != "" }})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, byFunc.Status, RunStatusStopped, "a predicate")
	mustEqual(t, IsRunTerminal(RunStatusStopped), true, "stopped ended")
	mustEqual(t, IsRunTerminal(RunStatusPaused), false, "paused did not end")
}

func TestPlannerCallsEachReadOnItsRoute(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/planner/starter":        {okAnswer(map[string]any{"configuration": map[string]any{"epochs": 1}})},
		"POST /api/planner/configuration": {okAnswer(map[string]any{"configuration": map[string]any{"epochs": 2}})},
		"POST /api/gpu/offers":            {okAnswer(map[string]any{"offers": []any{}})},
		"GET /api/gpu/offers/evaluation":  {okAnswer(map[string]any{"offers": []any{}})},
		"POST /api/planner/offer-cost":    {okAnswer(map[string]any{"cost": 1})},
		"GET /api/planner/profile-gains":  {okAnswer([]any{})},
	})
	ctx := testContext(t)
	model := "Qwen/Qwen3-1.7B"
	starter, err := client.Planner.Starter(ctx, model)
	if err != nil {
		t.Fatal(err)
	}
	if starter.Configuration == nil {
		t.Fatal("no starter settings")
	}
	steps := []func() error{
		func() error {
			_, err := client.Planner.Configuration(ctx, ResolveConfigurationQuery{HfRepoID: Ptr(model), DatasetID: Ptr("ds1")})
			return err
		},
		func() error {
			_, err := client.Planner.Offers(ctx, RankOffersRequest{RepoID: Ptr(model), DatasetID: Ptr("ds1")})
			return err
		},
		func() error {
			_, err := client.Planner.EvaluationOffers(ctx, RankEvaluationOffersParams{PackageSet: "eval", MinVRAM: 8, DiskBytes: 10})
			return err
		},
		func() error {
			_, err := client.Planner.Cost(ctx, EstimateOfferCostRequest{Model: Ptr(model), OfferID: Ptr("o1")})
			return err
		},
		func() error {
			_, err := client.Planner.History.ProfileGains(ctx, model)
			return err
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	runsMustSee(t, api,
		"GET /planner/starter?hfRepoId=Qwen%2FQwen3-1.7B null",
		`POST /planner/configuration {"hfRepoId":"Qwen/Qwen3-1.7B","datasetId":"ds1"}`,
		`POST /gpu/offers {"repoId":"Qwen/Qwen3-1.7B","datasetId":"ds1"}`,
		"GET /gpu/offers/evaluation?PackageSet=eval&MinVram=8&DiskBytes=10 null",
		`POST /planner/offer-cost {"model":"Qwen/Qwen3-1.7B","offerId":"o1"}`,
		"GET /planner/profile-gains?hfRepoId=Qwen%2FQwen3-1.7B null",
	)
}

func TestPlannerRequirementsAskWithTheStarterSettingsAndChoices(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{"POST /api/ds1/m1": {okAnswer(map[string]any{"id": "rq1", "status": "Waiting"})}})
	choices := &TrainingParameterChoices{TargetEffectiveBatch: Ptr(16), LinkAlphaToRank: true, Profile: "balanced"}
	asked, err := client.Planner.Requirements.Request(testContext(t), "ds1", "m1",
		AskRequirementsParams{Config: &RunConfig{BatchSize: 4}, Choices: choices, EditedFields: []string{"batchSize"}})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, asked.Status, RequirementsStatusWaiting, "status")
	var body struct {
		Config       map[string]any `json:"config"`
		Choices      map[string]any `json:"choices"`
		EditedFields []string       `json:"editedFields"`
	}
	if err := json.Unmarshal(api.callsTo("/ds1/m1")[0].body, &body); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, body.Config["batchSize"], any(4.0), "settings sent as a JSON object")
	mustEqual(t, runsCanonicalJSON(t, runsMarshal(t, body.Choices)),
		`{"linkAlphaToRank":true,"profile":"balanced","targetEffectiveBatch":16}`, "choices")
	mustEqual(t, strings.Join(body.EditedFields, ","), "batchSize", "edited fields")
}

func TestPlannerPrepareTakesTheMeasurementAsTheJSONTheRequirementsKept(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{"POST /api/planner/preparation": {okAnswer(map[string]any{"plan": map[string]any{"planHash": "p1"}})}})
	prepared, err := client.Planner.Prepare(testContext(t), PrepareTrainingRequest{HfRepoID: Ptr("Qwen/Qwen3-1.7B"), DatasetID: Ptr("ds1"),
		Measurement: json.RawMessage(`{"rows":10,"p95":512}`)})
	if err != nil {
		t.Fatal(err)
	}
	if prepared.Plan == nil || prepared.Plan.PlanHash != "p1" {
		t.Fatalf("plan %#v", prepared.Plan)
	}
	runsMustSee(t, api, `POST /planner/preparation {"hfRepoId":"Qwen/Qwen3-1.7B","datasetId":"ds1","measurement":{"rows":10,"p95":512}}`)
}

func TestPlannerRequirementsWaitForReadsUntilReadyAndAnswersAFailure(t *testing.T) {
	_, _, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/requirements/rq1": {okAnswer(map[string]any{"id": "rq1", "status": "Waiting"}), okAnswer(map[string]any{"id": "rq1", "status": "Ready"})},
		"GET /api/requirements/rq2": {okAnswer(map[string]any{"id": "rq2", "status": "Failed", "failureCode": "TOO_LONG"})},
	})
	ctx := testContext(t)
	ready, err := client.Planner.Requirements.WaitFor(ctx, "rq1", &RequirementsWaitOptions{PollInterval: runsFast, MaxPollInterval: runsFast})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, ready.Status, RequirementsStatusReady, "status")
	_, err = client.Planner.Requirements.WaitFor(ctx, "rq2", &RequirementsWaitOptions{PollInterval: runsFast, MaxPollInterval: runsFast})
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) || unexpected.Object.(*RequirementViewModel).FailureCode != "TOO_LONG" {
		t.Fatalf("want UnexpectedStatusError with the failure, got %T %v", err, err)
	}
}

func TestRunExportsAnswerTheMetricsFileAndWaitForATrackerExport(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/r1/export/metrics": {fileAnswerForRuns("text/csv", "step,loss\n1,0.5\n")},
		"GET /api/runs/r1/export/tracking/x1": {okAnswer(map[string]any{"id": "x1", "status": "sending"}),
			okAnswer(map[string]any{"id": "x1", "status": "completed"})},
	})
	ctx := testContext(t)
	file, err := client.Runs.Exports.Metrics(ctx, "r1", "wide")
	if err != nil {
		t.Fatal(err)
	}
	text, _ := io.ReadAll(file)
	_ = file.Close()
	mustEqual(t, string(text), "step,loss\n1,0.5\n", "file")
	done, err := client.Runs.Exports.WaitForTracking(ctx, "r1", "x1", &TrackingWaitOptions{PollInterval: runsFast, MaxPollInterval: runsFast})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, done.Status, "completed", "export status")
	mustEqual(t, runsSeen(t, api)[0], "GET /runs/r1/export/metrics?layout=wide null", "metrics file call")
}

func runsMarshal(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// fileAnswerForRuns answers a file of the given type.
func fileAnswerForRuns(contentType, text string) fakeAnswer {
	return func(w http.ResponseWriter, _ fakeCall) {
		w.Header().Set("Content-Type", contentType)
		_, _ = io.WriteString(w, text)
	}
}
