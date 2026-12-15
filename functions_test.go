package sigvard

import (
	"errors"
	"testing"
	"time"
)

func TestFunctionsMapEveryMethodToItsRouteAndArguments(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"GET /api/functions":                            {okAnswer([]any{map[string]any{"id": "fn1"}})},
		"GET /api/functions/fn1":                        {okAnswer(map[string]any{"id": "fn1", "versions": []any{}})},
		"GET /api/functions/search":                     {okAnswer(map[string]any{"items": []any{}})},
		"POST /api/functions/duplicates":                {okAnswer([]any{})},
		"POST /api/functions":                           {okAnswer("fn2")},
		"PUT /api/functions/fn1":                        {okAnswer(nil)},
		"POST /api/functions/fn1/versions":              {okAnswer(2)},
		"POST /api/functions/fn1/versions/2/check":      {okAnswer(nil)},
		"POST /api/functions/fn1/versions/2/projection": {okAnswer(map[string]any{"scores": []any{}})},
		"DELETE /api/functions/fn1":                     {okAnswer(nil)},
	})
	ctx := testContext(t)
	f := client.Functions
	list, err := f.List(ctx, FunctionKindReward)
	mustNoError(t, err)
	mustLen(t, list, 1, "functions")
	_, err = f.Get(ctx, "fn1")
	mustNoError(t, err)
	_, err = f.Search(ctx, SearchFunctionsParams{Q: Ptr("length")})
	mustNoError(t, err)
	_, err = f.Duplicates(ctx, FindFunctionDuplicatesRequest{Kind: Ptr("reward"), Source: Ptr("def reward(): ...")})
	mustNoError(t, err)
	id, err := f.Create(ctx, CreateFunctionRequest{Kind: Ptr("reward"), Name: Ptr("short"), Source: Ptr("def reward(): ...")})
	mustNoError(t, err)
	mustEqual(t, id, "fn2", "the new function")
	mustNoError(t, f.Update(ctx, "fn1", DescribeFunctionRequest{Name: Ptr("shorter")}))
	number, err := f.Version(ctx, "fn1", AddFunctionVersionRequest{Source: Ptr("def reward(): ...")})
	mustNoError(t, err)
	mustEqual(t, number, 2, "the new version")
	mustNoError(t, f.Check(ctx, "fn1", 2))
	projection, err := f.Project(ctx, "fn1", 2, &ProjectFunctionRequest{Samples: []ProjectionSample{{Prompt: Ptr("p"), Completion: Ptr("c")}}})
	mustNoError(t, err)
	mustJSON(t, projection, `{"scores":[]}`)
	mustNoError(t, f.Delete(ctx, "fn1"))
	_, err = f.List(ctx, "")
	mustNoError(t, err)

	calls := api.allCalls()
	mustRoutes(t, routesOf(calls), []string{
		"GET /functions?kind=reward",
		"GET /functions/fn1",
		"GET /functions/search?q=length",
		"POST /functions/duplicates",
		"POST /functions",
		"PUT /functions/fn1",
		"POST /functions/fn1/versions",
		"POST /functions/fn1/versions/2/check",
		"POST /functions/fn1/versions/2/projection",
		"DELETE /functions/fn1",
		"GET /functions",
	})
	mustJSON(t, calls[5].body, `{"name":"shorter"}`)
	mustJSON(t, calls[8].body, `{"samples":[{"prompt":"p","completion":"c"}]}`)
}

func functionWithCheck(status string) fakeAnswer {
	return okAnswer(map[string]any{"id": "fn1", "versions": []any{
		map[string]any{"number": 1, "check": map[string]any{"status": "approved"}},
		map[string]any{"number": 2, "check": map[string]any{"status": status, "findings": []any{}, "note": "n"}},
	}})
}

var fastCheckWait = &FunctionCheckWaitOptions{PollInterval: time.Millisecond, MaxPollInterval: 2 * time.Millisecond}

func TestFunctionsWaitUntilTheVersionsCheckIsApprovedAndAnswerTheVersion(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{"GET /api/functions/fn1": {
		functionWithCheck("pending"), functionWithCheck("pending"), functionWithCheck("approved"),
	}})
	version, err := client.Functions.WaitForCheck(testContext(t), "fn1", 2, fastCheckWait)
	mustNoError(t, err)
	mustEqual(t, version.Number, 2, "the version")
	mustEqual(t, version.Check.Status, FunctionCheckStatusApproved, "the verdict")
	mustLen(t, api.callsTo("/functions/fn1"), 3, "reads")
}

func TestFunctionsWaitAnswersUnexpectedStatusErrorWithTheVersionWhenTheCheckRejectsIt(t *testing.T) {
	_, client := newDataClient(t, map[string][]fakeAnswer{"GET /api/functions/fn1": {
		functionWithCheck("pending"), functionWithCheck("rejected"),
	}})
	_, err := client.Functions.WaitForCheck(testContext(t), "fn1", 2, fastCheckWait)
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) {
		t.Fatalf("not an unexpected status: %v", err)
	}
	mustEqual(t, unexpected.ObjectStatus, "rejected", "the verdict")
	version := unexpected.Object.(*FunctionVersionView)
	mustEqual(t, version.Number, 2, "the version")
	mustEqual(t, version.Check.Note, "n", "the note")

	_, terminal := newDataClient(t, map[string][]fakeAnswer{"GET /api/functions/fn1": {functionWithCheck("failed")}})
	failed, err := terminal.Functions.WaitForCheck(testContext(t), "fn1", 2, &FunctionCheckWaitOptions{
		Until: []FunctionCheckStatus{FunctionCheckTerminal}, PollInterval: time.Millisecond, MaxPollInterval: 2 * time.Millisecond})
	mustNoError(t, err)
	mustEqual(t, failed.Check.Status, FunctionCheckStatusFailed, "the terminal verdict")

	_, missing := newDataClient(t, map[string][]fakeAnswer{"GET /api/functions/fn1": {functionWithCheck("approved")}})
	_, err = missing.Functions.WaitForCheck(testContext(t), "fn1", 7, fastCheckWait)
	var notFound *NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("not a missing version: %v", err)
	}
}

func TestFunctionsWaitFollowsTheFunctionsLiveTopic(t *testing.T) {
	hub := newFakeHub(t)
	api := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/functions/fn1": {
		functionWithCheck("pending"), functionWithCheck("approved"),
	}})
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubFunctions: hub}, WithBaseURL(api.baseURL()))
	done := make(chan error, 1)
	go func() {
		_, err := client.Functions.WaitForCheck(testContext(t), "fn1", 2, &FunctionCheckWaitOptions{
			PollInterval: time.Minute, MaxPollInterval: time.Minute})
		done <- err
	}()
	eventually(t, "the wait's subscription", func() bool {
		return hub.count(func() int { return len(hub.subscribes) }) == 1
	})
	hub.push("function:fn1:detail", map[string]any{"id": "fn1"})
	select {
	case err := <-done:
		mustNoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("the push did not wake the wait")
	}
}
