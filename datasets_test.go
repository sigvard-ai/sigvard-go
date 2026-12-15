package sigvard

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// newDataClient answers a client on the fake API with an access token already held, so no key exchange is called. Its
// hubs are an address nothing answers at, so a wait's live follow fails and the wait reads on its own.
func newDataClient(t *testing.T, routes map[string][]fakeAnswer) (*fakeAPI, *Client) {
	t.Helper()
	api := newFakeAPI(t, routes)
	hubs := map[string]string{}
	for _, hub := range []LiveHub{HubDatasets, HubModels, HubFunctions} {
		hubs[string(hub)] = "http://127.0.0.1:1/hubs/" + string(hub)
	}
	token := fakeJWT(map[string]any{"orgId": "org-1", "perm": []string{"datasets:write"},
		"exp": time.Now().Add(time.Hour).Unix()})
	client, err := NewClient(WithAccessToken(token), WithBaseURL(api.baseURL()), WithHubURLs(hubs))
	if err != nil {
		t.Fatal(err)
	}
	client.Events.timings = testLiveTimings
	t.Cleanup(func() { _ = client.Close() })
	return api, client
}

// routeOf answers a call as `METHOD /path?query`, without /api, its query in name order.
func routeOf(call fakeCall) string {
	route := call.method + " " + strings.TrimPrefix(call.path, "/api")
	values, _ := url.ParseQuery(call.query)
	if encoded := values.Encode(); encoded != "" {
		route += "?" + encoded
	}
	return route
}

func routesOf(calls []fakeCall) []string {
	out := make([]string, 0, len(calls))
	for _, call := range calls {
		out = append(out, routeOf(call))
	}
	return out
}

func mustRoutes(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("routes:\n got %q\nwant %q", got, want)
	}
}

func mustJSON(t *testing.T, body []byte, want string) {
	t.Helper()
	var got, expected any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("body %q: %v", body, err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	gotText, _ := json.Marshal(got)
	wantText, _ := json.Marshal(expected)
	if string(gotText) != string(wantText) {
		t.Fatalf("body: got %s, want %s", gotText, wantText)
	}
}

func mustNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDatasetsMapEveryPlainMethodToItsRouteAndArguments(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"GET /api/datasets":                               {okAnswer([]any{map[string]any{"id": "d1"}})},
		"GET /api/datasets/d1":                            {okAnswer(map[string]any{"id": "d1", "status": 0})},
		"GET /api/datasets/search":                        {okAnswer(map[string]any{"items": []any{}})},
		"POST /api/datasets/imports":                      {okAnswer(map[string]any{"id": "i1", "status": "queued"})},
		"POST /api/datasets/sources/bucket":               {okAnswer(map[string]any{"objects": []any{}})},
		"PUT /api/datasets/d1/name":                       {okAnswer(nil)},
		"DELETE /api/datasets/d1":                         {okAnswer(nil)},
		"POST /api/datasets/d1/rows/query":                {okAnswer(map[string]any{"rows": []any{}})},
		"POST /api/datasets/d1/rows/sql":                  {okAnswer(map[string]any{"columns": []any{}})},
		"POST /api/datasets/d1/analyze":                   {okAnswer(map[string]any{"state": "queued"})},
		"GET /api/datasets/d1/analysis":                   {okAnswer(map[string]any{"state": "ready"})},
		"POST /api/datasets/d1/quality":                   {okAnswer(map[string]any{"exactDuplicates": 0})},
		"POST /api/datasets/d1/quality/clean":             {okAnswer(map[string]any{"id": "d1", "revision": 3})},
		"POST /api/datasets/d1/corrections":               {okAnswer(map[string]any{"id": "d1"})},
		"GET /api/datasets/d1/personal-data":              {okAnswer(map[string]any{"findings": []any{}})},
		"PUT /api/datasets/d1/personal-data/not-personal": {okAnswer(nil)},
		"GET /api/datasets/limits":                        {okAnswer(map[string]any{"uploadsPerDay": 10})},
		"GET /api/datasets/imports":                       {okAnswer([]any{})},
		"GET /api/datasets/imports/i1":                    {okAnswer(map[string]any{"id": "i1", "status": "running"})},
		"POST /api/datasets/imports/i1/cancel":            {okAnswer(map[string]any{"id": "i1", "status": "cancelled"})},
		"GET /api/datasets/d1/revisions":                  {okAnswer([]any{map[string]any{"revision": 1, "current": true}})},
		"POST /api/datasets/d1/revisions/1/switch":        {okAnswer(map[string]any{"id": "d1", "revision": 1})},
		"POST /api/datasets/d1/revisions/2/duplicate":     {okAnswer(map[string]any{"id": "d1", "revision": 4})},
		"POST /api/datasets/d1/imports":                   {okAnswer(map[string]any{"id": "i2", "status": "queued"})},
		"GET /api/datasets/sources/hub/datasets":          {okAnswer([]any{})},
		"GET /api/datasets/sources/hub":                   {okAnswer(map[string]any{"commit": "c1"})},
		"GET /api/datasets/sources/hub/config":            {okAnswer(map[string]any{"splits": []any{}})},
		"GET /api/datasets/sources/hub/preview":           {okAnswer(map[string]any{"rows": []any{}})},
		"POST /api/datasets/d1/corpus/encoding/continue":  {okAnswer(map[string]any{"id": "d1", "status": 0})},
		"GET /api/datasets/d1/measurement":                {okAnswer(map[string]any{"running": true, "readBytes": 5, "totalBytes": 10})},
	})
	ctx := testContext(t)
	d := client.Datasets
	revision := strings.Repeat("a", 40)

	list, err := d.List(ctx)
	mustNoError(t, err)
	mustLen(t, list, 1, "datasets")
	mustEqual(t, list[0].ID, "d1", "the listed dataset")
	got, err := d.Get(ctx, "d1")
	mustNoError(t, err)
	mustEqual(t, got.ID, "d1", "the dataset")
	_, err = d.Search(ctx, SearchDatasetsParams{Q: Ptr("chat"), Limit: Ptr(5)})
	mustNoError(t, err)
	_, err = d.Import(ctx, StartDatasetImportRequest{Kind: Ptr("huggingface"), Repository: Ptr("org/set"), Split: Ptr("train"), Limit: Ptr(int64(2000))})
	mustNoError(t, err)
	_, err = d.DescribeBucket(ctx, BucketSourceRequest{Path: Ptr("data/")})
	mustNoError(t, err)
	mustNoError(t, d.Rename(ctx, "d1", "New name"))
	mustNoError(t, d.Delete(ctx, "d1"))
	_, err = d.Query(ctx, "d1", DatasetRowsQueryRequest{})
	mustNoError(t, err)
	_, err = d.SQL(ctx, "d1", "SELECT count(*) FROM rows", nil)
	mustNoError(t, err)
	_, err = d.Analyze(ctx, "d1", AnalyzeDatasetRequest{Tokenizer: Ptr("org/model"), TokenizerRevision: &revision, Objective: Ptr(Objective("sft"))})
	mustNoError(t, err)
	analysis, err := d.Analysis(ctx, "d1")
	mustNoError(t, err)
	if analysis == nil {
		t.Fatal("no analysis")
	}
	_, err = d.Quality(ctx, "d1", Ptr(2))
	mustNoError(t, err)
	_, err = d.Clean(ctx, "d1", CleanDatasetRevisionRequest{})
	mustNoError(t, err)
	_, err = d.Correct(ctx, "d1", AddCorrectedRowRequest{})
	mustNoError(t, err)
	_, err = d.PersonalData(ctx, "d1")
	mustNoError(t, err)
	mustNoError(t, d.MarkNotPersonal(ctx, "d1", MarkNotPersonalRequest{}))
	_, err = d.Limits(ctx)
	mustNoError(t, err)
	_, err = d.Imports.List(ctx)
	mustNoError(t, err)
	_, err = d.Imports.Get(ctx, "i1")
	mustNoError(t, err)
	_, err = d.Imports.Cancel(ctx, "i1")
	mustNoError(t, err)
	_, err = d.Revisions.List(ctx, "d1")
	mustNoError(t, err)
	_, err = d.Revisions.Switch(ctx, "d1", 1)
	mustNoError(t, err)
	_, err = d.Revisions.Duplicate(ctx, "d1", 2)
	mustNoError(t, err)
	_, err = d.Revisions.Import(ctx, "d1", StartDatasetImportRequest{Kind: Ptr("url"), URL: Ptr("https://example.com/a.jsonl")})
	mustNoError(t, err)
	_, err = d.Hub.Search(ctx, &ListHubDatasetsParams{Search: Ptr("chat")})
	mustNoError(t, err)
	_, err = d.Hub.Describe(ctx, "org/set", "main")
	mustNoError(t, err)
	_, err = d.Hub.Config(ctx, DescribeHubDatasetConfigParams{Repository: Ptr("org/set"), Commit: Ptr("c1"), Config: Ptr("default")})
	mustNoError(t, err)
	_, err = d.Hub.Preview(ctx, PreviewHubDatasetRowsParams{Repository: Ptr("org/set"), Commit: Ptr("c1"), Config: Ptr("default"), Split: Ptr("train")})
	mustNoError(t, err)
	continued, err := d.ContinueEncoding(ctx, "d1")
	mustNoError(t, err)
	mustEqual(t, continued.ID, "d1", "the continued dataset")
	progress, err := d.MeasurementProgress(ctx, "d1", "org/model", revision)
	mustNoError(t, err)
	if progress == nil {
		t.Fatal("no measurement progress")
	}

	mustRoutes(t, routesOf(api.allCalls()), []string{
		"GET /datasets",
		"GET /datasets/d1",
		"GET /datasets/search?limit=5&q=chat",
		"POST /datasets/imports",
		"POST /datasets/sources/bucket",
		"PUT /datasets/d1/name",
		"DELETE /datasets/d1",
		"POST /datasets/d1/rows/query",
		"POST /datasets/d1/rows/sql",
		"POST /datasets/d1/analyze",
		"GET /datasets/d1/analysis",
		"POST /datasets/d1/quality",
		"POST /datasets/d1/quality/clean",
		"POST /datasets/d1/corrections",
		"GET /datasets/d1/personal-data",
		"PUT /datasets/d1/personal-data/not-personal",
		"GET /datasets/limits",
		"GET /datasets/imports",
		"GET /datasets/imports/i1",
		"POST /datasets/imports/i1/cancel",
		"GET /datasets/d1/revisions",
		"POST /datasets/d1/revisions/1/switch",
		"POST /datasets/d1/revisions/2/duplicate",
		"POST /datasets/d1/imports",
		"GET /datasets/sources/hub/datasets?search=chat",
		"GET /datasets/sources/hub?repository=org%2Fset&revision=main",
		"GET /datasets/sources/hub/config?commit=c1&config=default&repository=org%2Fset",
		"GET /datasets/sources/hub/preview?commit=c1&config=default&repository=org%2Fset&split=train",
		"POST /datasets/d1/corpus/encoding/continue",
		"GET /datasets/d1/measurement?tokenizer=org%2Fmodel&tokenizerRevision=" + revision,
	})
	bodyOf := func(path string) []byte {
		for _, call := range api.allCalls() {
			if call.path == "/api"+path && call.method != http.MethodGet {
				return call.body
			}
		}
		t.Fatalf("no call to %s", path)
		return nil
	}
	mustJSON(t, bodyOf("/datasets/imports"), `{"kind":"huggingface","repository":"org/set","split":"train","limit":2000}`)
	mustJSON(t, bodyOf("/datasets/d1/name"), `{"name":"New name"}`)
	mustJSON(t, bodyOf("/datasets/d1/rows/sql"), `{"sql":"SELECT count(*) FROM rows"}`)
	mustJSON(t, bodyOf("/datasets/d1/quality"), `{"revision":2}`)
	mustJSON(t, bodyOf("/datasets/d1/analyze"), `{"tokenizer":"org/model","tokenizerRevision":"`+revision+`","objective":"sft"}`)
}

func TestDatasetsPageTheCatalogueByItsNextOffset(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"GET /api/datasets/page": {
			okAnswer(map[string]any{"items": []any{map[string]any{"id": "a"}, map[string]any{"id": "b"}}, "total": 3, "next": 2}),
			okAnswer(map[string]any{"items": []any{map[string]any{"id": "c"}}, "total": 3, "next": nil}),
		},
	})
	items, err := Collect(client.Datasets.Page(&ListDatasetPageParams{Q: Ptr("chat"), Limit: Ptr(2)}).All(testContext(t)), 0)
	mustNoError(t, err)
	var ids []string
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	mustRoutes(t, ids, []string{"a", "b", "c"})
	mustRoutes(t, routesOf(api.allCalls()), []string{
		"GET /datasets/page?Limit=2&Q=chat",
		"GET /datasets/page?Limit=2&Offset=2&Q=chat",
	})
}

func TestDatasetsReadTheRowsPageByPageWithOffsetAndLimitUntilTheTotal(t *testing.T) {
	rows := make([]map[string]any, 5)
	for i := range rows {
		rows[i] = map[string]any{"index": i}
	}
	page := func(w http.ResponseWriter, call fakeCall) {
		query, _ := url.ParseQuery(call.query)
		offset, _ := strconv.Atoi(query.Get("Offset"))
		limit, _ := strconv.Atoi(query.Get("Limit"))
		okAnswer(map[string]any{"rows": rows[offset:min(offset+limit, len(rows))], "total": len(rows), "offset": offset})(w, call)
	}
	api, client := newDataClient(t, map[string][]fakeAnswer{"GET /api/datasets/d1/rows": {page}})
	ctx := testContext(t)
	var seen []int64
	for row, err := range client.Datasets.Rows("d1", &DatasetRowsOptions{Limit: 2, Search: "x"}).All(ctx) {
		mustNoError(t, err)
		seen = append(seen, row.Index)
	}
	if !slices.Equal(seen, []int64{0, 1, 2, 3, 4}) {
		t.Fatalf("rows: %v", seen)
	}
	mustRoutes(t, routesOf(api.allCalls()), []string{
		"GET /datasets/d1/rows?Limit=2&Offset=0&Search=x",
		"GET /datasets/d1/rows?Limit=2&Offset=2&Search=x",
		"GET /datasets/d1/rows?Limit=2&Offset=4&Search=x",
	})
	rest, err := Collect(client.Datasets.Rows("d1", &DatasetRowsOptions{Offset: 3, Limit: 10}).All(ctx), 0)
	mustNoError(t, err)
	mustLen(t, rest, 2, "the rows from 3")
	mustEqual(t, rest[0].Index, int64(3), "the first row from 3")
}

func TestDatasetStatusNamesTheNumericStatusAsTheDatasetsServiceDoes(t *testing.T) {
	var names []DatasetStatus
	for status := range 10 {
		names = append(names, DatasetStatusOf(status))
	}
	want := []DatasetStatus{"draft", "processing", "analysed", "failed", "deleted", "profiling", "goalConfirmation",
		"datasetUnderstanding", "analysisPlanning", "unknown"}
	if !slices.Equal(names, want) {
		t.Fatalf("names: %v", names)
	}
	mustEqual(t, DatasetStatusOf(-1), DatasetStatusUnknown, "a negative status")
}

// fastDatasetWait polls at once, with a tiny longest pause.
func fastDatasetWait(o DatasetWaitOptions) *DatasetWaitOptions {
	o.PollInterval, o.MaxPollInterval = time.Millisecond, 2*time.Millisecond
	return &o
}

func TestDatasetsWaitAnswersADatasetThatExistsAtOnceEvenOneInAPortalReading(t *testing.T) {
	for _, status := range []int{0, 1, 2, 5, 8} {
		api, client := newDataClient(t, map[string][]fakeAnswer{"GET /api/datasets/d1": {okAnswer(map[string]any{"id": "d1", "status": status})}})
		dataset, err := client.Datasets.WaitFor(testContext(t), "d1", nil)
		mustNoError(t, err)
		mustEqual(t, dataset.Status, status, "the status")
		mustLen(t, api.allCalls(), 1, "the reads")
	}
}

func TestDatasetsWaitForANamedStatusWhenAskedBoundedByDefault(t *testing.T) {
	_, client := newDataClient(t, map[string][]fakeAnswer{"GET /api/datasets/d1": {
		okAnswer(map[string]any{"id": "d1", "status": 1}), okAnswer(map[string]any{"id": "d1", "status": 1}),
		okAnswer(map[string]any{"id": "d1", "status": 2}),
	}})
	var seen []int
	ready, err := client.Datasets.WaitFor(testContext(t), "d1", fastDatasetWait(DatasetWaitOptions{
		Until: []DatasetStatus{DatasetStatusAnalysed}, OnUpdate: func(dataset *DatasetView) { seen = append(seen, dataset.Status) }}))
	mustNoError(t, err)
	mustEqual(t, ready.Status, 2, "the status")
	if !slices.Equal(seen, []int{1, 1, 2}) {
		t.Fatalf("updates: %v", seen)
	}

	defer func(was time.Duration) { datasetPortalReadingWait = was }(datasetPortalReadingWait)
	datasetPortalReadingWait = 50 * time.Millisecond
	_, stuck := newDataClient(t, map[string][]fakeAnswer{"GET /api/datasets/d1": {okAnswer(map[string]any{"id": "d1", "status": 1})}})
	_, err = stuck.Datasets.WaitFor(context.Background(), "d1", fastDatasetWait(DatasetWaitOptions{Until: []DatasetStatus{DatasetStatusAnalysed}}))
	var timeout *TimeoutError
	if !errors.As(err, &timeout) {
		t.Fatalf("not a timeout: %v", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("not a deadline: %v", err)
	}

	_, terminal := newDataClient(t, map[string][]fakeAnswer{"GET /api/datasets/d1": {
		okAnswer(map[string]any{"id": "d1", "status": 1}), okAnswer(map[string]any{"id": "d1", "status": 6}),
	}})
	reading, err := terminal.Datasets.WaitFor(testContext(t), "d1", fastDatasetWait(DatasetWaitOptions{Until: []DatasetStatus{DatasetTerminal}}))
	mustNoError(t, err)
	mustEqual(t, DatasetStatusOf(reading.Status), DatasetStatusGoalConfirmation, "the terminal status")
}

func TestDatasetsWaitAnswersUnexpectedStatusErrorWithTheDatasetWhenItFailed(t *testing.T) {
	_, client := newDataClient(t, map[string][]fakeAnswer{"GET /api/datasets/d1": {
		okAnswer(map[string]any{"id": "d1", "status": 1}), okAnswer(map[string]any{"id": "d1", "status": 3}),
	}})
	_, err := client.Datasets.WaitFor(testContext(t), "d1", fastDatasetWait(DatasetWaitOptions{Until: []DatasetStatus{DatasetStatusAnalysed}}))
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) {
		t.Fatalf("not an unexpected status: %v", err)
	}
	mustEqual(t, unexpected.ObjectStatus, "failed", "the status")
	dataset, ok := unexpected.Object.(*DatasetView)
	if !ok || dataset.Status != 3 {
		t.Fatalf("the object: %#v", unexpected.Object)
	}
}

func TestDatasetsWaitFollowsTheDatasetsLiveTopic(t *testing.T) {
	hub := newFakeHub(t)
	api := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/datasets/d1": {
		okAnswer(map[string]any{"id": "d1", "status": 1}), okAnswer(map[string]any{"id": "d1", "status": 2}),
	}})
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubDatasets: hub}, WithBaseURL(api.baseURL()))
	done := make(chan error, 1)
	go func() {
		_, err := client.Datasets.WaitFor(testContext(t), "d1", &DatasetWaitOptions{
			Until: []DatasetStatus{DatasetStatusAnalysed}, PollInterval: time.Minute, MaxPollInterval: time.Minute})
		done <- err
	}()
	eventually(t, "the wait's subscription", func() bool {
		return hub.count(func() int { return len(hub.subscribes) }) == 1
	})
	hub.push("dataset:d1:detail", map[string]any{"id": "d1", "status": 2})
	select {
	case err := <-done:
		mustNoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("the push did not wake the wait")
	}
	mustEqual(t, hub.count(func() int { return len(hub.subscribes) }), 1, "subscriptions")
}

func TestDatasetsAnswerAStillRunningMeasurementAsATypedRefusal(t *testing.T) {
	_, client := newDataClient(t, map[string][]fakeAnswer{"POST /api/datasets/d1/analyze": {refusedAnswer("MEASUREMENT_RUNNING: The measurement is still running.", 4154, 200)}})
	_, err := client.Datasets.Analyze(testContext(t), "d1", AnalyzeDatasetRequest{Tokenizer: Ptr("org/model"),
		TokenizerRevision: Ptr(strings.Repeat("a", 40)), Brief: Ptr(true)})
	var refused *RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("not a refusal: %v", err)
	}
	mustEqual(t, refused.Code, "MEASUREMENT_RUNNING", "the code")
}

func TestDatasetImportsWaitForCompletionAndReportAFailedOne(t *testing.T) {
	_, client := newDataClient(t, map[string][]fakeAnswer{
		"GET /api/datasets/imports/i1": {
			okAnswer(map[string]any{"id": "i1", "status": "queued"}), okAnswer(map[string]any{"id": "i1", "status": "running"}),
			okAnswer(map[string]any{"id": "i1", "status": "completed", "datasetId": "d1", "revision": 1}),
		},
		"GET /api/datasets/imports/i2": {
			okAnswer(map[string]any{"id": "i2", "status": "running"}),
			okAnswer(map[string]any{"id": "i2", "status": "failed", "failureMessage": "No such split."}),
		},
	})
	fast := &DatasetImportWaitOptions{PollInterval: time.Millisecond, MaxPollInterval: 2 * time.Millisecond}
	job, err := client.Datasets.Imports.WaitFor(testContext(t), "i1", fast)
	mustNoError(t, err)
	mustEqual(t, job.Status, "completed", "the status")
	mustEqual(t, job.DatasetID, "d1", "the dataset")
	_, err = client.Datasets.Imports.WaitFor(testContext(t), "i2", fast)
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) {
		t.Fatalf("not an unexpected status: %v", err)
	}
	mustEqual(t, unexpected.ObjectStatus, "failed", "the status")
	mustEqual(t, unexpected.Object.(*DatasetImportView).FailureMessage, "No such split.", "the failure")
}

func TestDatasetsPassTheRefusalThroughAsATypedError(t *testing.T) {
	_, client := newDataClient(t, map[string][]fakeAnswer{"GET /api/datasets/nope": {jsonAnswer(404,
		map[string]any{"isSuccess": false, "resultCode": 404, "message": "No such dataset."})}})
	_, err := client.Datasets.Get(testContext(t), "nope")
	var notFound *NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("not a not-found: %v", err)
	}
}
