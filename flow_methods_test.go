package sigvard

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

// The Go form of the flows parts of the TypeScript SDK's test/training.test.ts and test/flowsAndRecipes.test.ts
// (roadmap item F50.5).

func TestFlowsLaunchOnlyOnTheBudgetTheCallerNamed(t *testing.T) {
	flowView := map[string]any{"id": "f1", "settings": map[string]any{"budgetUsd": 40}}
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/flows/f1":             {okAnswer(flowView)},
		"POST /api/flows/f1/runs":       {okAnswer(map[string]any{"id": "fr1", "flowId": "f1", "status": "queued"})},
		"POST /api/flows/f1/triggers":   {okAnswer(map[string]any{"id": "tr1"})},
		"GET /api/flow-runs/fr1":        {okAnswer(map[string]any{"id": "fr1", "flowId": "f1", "status": "failed", "budget": 40})},
		"POST /api/flow-runs/fr1/rerun": {okAnswer(map[string]any{"id": "fr2", "flowId": "f1", "status": "queued"})},
		"POST /api/flow-runs/fr1/fork":  {okAnswer(map[string]any{"id": "fr3", "flowId": "f2", "status": "queued"})},
	})
	ctx := context.Background()
	_, err := client.Flows.Launch(ctx, "f1", FlowBudget{BudgetUsd: Ptr(25.0)})
	mustRefuse(t, err, "budget of 40")
	_, err = client.Flows.Launch(ctx, "f1", FlowBudget{})
	mustRefuse(t, err, "budgetUsd")
	mustLen(t, resultsSeen(api, "POST"), 0, "launches before the budget is named")

	run, err := client.Flows.Launch(ctx, "f1", FlowBudget{BudgetUsd: Ptr(40.0)})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, run.ID, "fr1", "flow run")
	if _, err := client.Flows.Triggers.Set(ctx, "f1", FlowTriggerRequest{EveryHours: Ptr(24)}, FlowBudget{BudgetUsd: Ptr(40.0)}); err != nil {
		t.Fatal(err)
	}
	_, err = client.Flows.Triggers.Set(ctx, "f1", FlowTriggerRequest{EveryHours: Ptr(24)}, FlowBudget{NoBudget: true})
	mustRefuse(t, err, "budget of 40")
	_, err = client.Flows.Runs.Rerun(ctx, "fr1", FlowFollowParams{FlowBudget: FlowBudget{NoBudget: true}})
	mustRefuse(t, err, "not none")
	if _, err := client.Flows.Runs.Rerun(ctx, "fr1", FlowFollowParams{FlowBudget: FlowBudget{BudgetUsd: Ptr(40.0)}, Note: Ptr("again")}); err != nil {
		t.Fatal(err)
	}
	_, err = client.Flows.Runs.Fork(ctx, "fr1", FlowFollowParams{FlowBudget: FlowBudget{BudgetUsd: Ptr(40.0)}, Stage: Ptr("dpo"),
		Settings: &FlowSettings{BudgetUsd: Ptr(60.0)}})
	mustRefuse(t, err, "budget of 60")
	if _, err := client.Flows.Runs.Fork(ctx, "fr1", FlowFollowParams{FlowBudget: FlowBudget{BudgetUsd: Ptr(60.0)}, Stage: Ptr("dpo"),
		Settings: &FlowSettings{BudgetUsd: Ptr(60.0)}}); err != nil {
		t.Fatal(err)
	}
	posts := resultsSeen(api, "POST")
	mustLines(t, posts[:3], []string{
		"POST /flows/f1/runs null",
		`POST /flows/f1/triggers {"everyHours":24}`,
		`POST /flow-runs/fr1/rerun {"note":"again"}`,
	})
	mustLen(t, posts, 4, "posts")
	var fork struct {
		Stage    string `json:"stage"`
		Settings struct {
			BudgetUsd float64 `json:"budgetUsd"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(api.callsTo("/fork")[0].body, &fork); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, fork.Stage, "dpo", "fork stage")
	mustEqual(t, fork.Settings.BudgetUsd, 60.0, "fork budget")
}

func TestFlowsAFlowWithoutABudgetLaunchesOnNoBudget(t *testing.T) {
	_, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/flows/f9":       {okAnswer(map[string]any{"id": "f9", "settings": map[string]any{"budgetUsd": nil}})},
		"POST /api/flows/f9/runs": {okAnswer(map[string]any{"id": "fr9", "flowId": "f9", "status": "queued"})},
		"GET /api/flow-runs/fr9":  {okAnswer(map[string]any{"id": "fr9", "flowId": "f9", "status": "failed", "budget": nil})},
	})
	ctx := context.Background()
	_, err := client.Flows.Launch(ctx, "f9", FlowBudget{BudgetUsd: Ptr(10.0)})
	mustRefuse(t, err, "budget of none")
	if _, err := client.Flows.Launch(ctx, "f9", FlowBudget{NoBudget: true}); err != nil {
		t.Fatal(err)
	}
	_, err = client.Flows.Runs.ResumeFrom(ctx, "fr9", FlowFollowParams{FlowBudget: FlowBudget{BudgetUsd: Ptr(10.0)}, Stage: Ptr("sft")})
	mustRefuse(t, err, "budget of none")
}

func TestFlowsWaitForAFlowRunAndReadTheNextReviewItem(t *testing.T) {
	_, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/flow-runs/fr1": {
			okAnswer(map[string]any{"id": "fr1", "flowId": "f1", "status": "running"}),
			okAnswer(map[string]any{"id": "fr1", "flowId": "f1", "status": "running"}),
			okAnswer(map[string]any{"id": "fr1", "flowId": "f1", "status": "completed"}),
		},
		"GET /api/flow-runs/fr2": {okAnswer(map[string]any{"id": "fr2", "flowId": "f1", "status": "cancelled"})},
		"GET /api/flows/reviews/rv1/next": {
			okAnswer(map[string]any{"itemId": "i1", "prompt": "p", "position": 1, "total": 2}),
			noContentAnswer(),
		},
	})
	ctx := context.Background()
	run, err := client.Flows.Runs.WaitFor(ctx, "fr1", &FlowRunWaitOptions{PollInterval: fastPoll, MaxPollInterval: fastMaxPoll})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, run.Status, "completed", "flow run")
	var unexpected *UnexpectedStatusError
	if _, err := client.Flows.Runs.WaitFor(ctx, "fr2", &FlowRunWaitOptions{PollInterval: fastPoll, MaxPollInterval: fastMaxPoll}); !errors.As(err, &unexpected) {
		t.Fatalf("a cancelled flow run: %T %v", err, err)
	}

	item, err := client.Flows.Reviews.Next(ctx, "rv1")
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, item.ItemID, "i1", "next item")
	item, err = client.Flows.Reviews.Next(ctx, "rv1")
	if err != nil || item != nil {
		t.Fatalf("nothing left: %v %v", item, err)
	}
}

func TestFlowsCreateWhatTheBuilderWrote(t *testing.T) {
	api, client := resultsClient(t, map[string][]fakeAnswer{"POST /api/flows": {okAnswer(map[string]any{"id": "f1"})}})
	request, err := client.Flows.Builder("one").Stage("sft", FlowStageSpec{Kind: FlowStageKindTrain}).Build()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Flows.Create(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Name  string `json:"name"`
		Graph struct {
			Stages []struct {
				Key string `json:"key"`
			} `json:"stages"`
		} `json:"graph"`
	}
	if err := json.Unmarshal(api.callsTo("/api/flows")[0].body, &sent); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, sent.Name, "one", "flow name")
	mustEqual(t, sent.Graph.Stages[0].Key, "sft", "stage key")
}

func timelineEntry(at, kind string) map[string]any {
	return map[string]any{"at": at, "kind": kind, "text": kind}
}

func TestFlowsTimelineReadsWhatIsThereOldestFirstWithoutFollowing(t *testing.T) {
	_, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/flows/f1/timeline": {okAnswer([]any{timelineEntry("2026-12-15T10:00:01Z", "edit"), timelineEntry("2026-12-15T10:00:00Z", "created")})},
	})
	stream := client.Flows.FollowTimeline(testContext(t), "f1", &FlowTimelineOptions{NoFollow: true})
	entries, err := Collect(stream.All(), 0)
	if err != nil {
		t.Fatal(err)
	}
	mustLen(t, entries, 2, "entries")
	mustEqual(t, entries[0].Kind, "created", "oldest first")
}

func TestFlowsTimelinePollsWhereTheLiveChannelCannotBeUsed(t *testing.T) {
	first := []any{timelineEntry("2026-12-15T10:00:00Z", "created")}
	later := []any{timelineEntry("2026-12-15T10:00:00Z", "created"), timelineEntry("2026-12-15T10:05:00Z", "launch")}
	_, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/flows/f1/timeline": {okAnswer(first), okAnswer(later)},
	})
	stream := client.Flows.FollowTimeline(testContext(t), "f1", &FlowTimelineOptions{PollInterval: 5 * time.Millisecond})
	defer stream.Close()
	mustEqual(t, nextOf(t, stream).Kind, "created", "the history")
	mustEqual(t, nextOf(t, stream).Kind, "launch", "what a poll found, once")
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if stream.Next() {
		t.Fatal("the stream went on after Close")
	}
}

func TestFlowsTimelineFollowsTheTopicAndGivesNothingTwice(t *testing.T) {
	hub := newFakeHub(t)
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"GET /api/flows/" + testRunID + "/timeline": {okAnswer([]any{timelineEntry("2026-12-15T10:00:00Z", "created")})},
	})
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: hub}, WithBaseURL(api.baseURL()))
	stream := client.Flows.FollowTimeline(testContext(t), testRunID, &FlowTimelineOptions{PollInterval: time.Minute})
	defer stream.Close()
	mustEqual(t, nextOf(t, stream).Kind, "created", "the history")
	eventually(t, "the subscription", func() bool { return hub.count(func() int { return len(hub.subscribes) }) == 1 })
	hub.push("flow:"+testRunWire+":timeline", []any{timelineEntry("2026-12-15T10:05:00Z", "launch"), timelineEntry("2026-12-15T10:00:00Z", "created")})
	mustEqual(t, nextOf(t, stream).Kind, "launch", "the pushed entry, the known one dropped")
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the unsubscribe", func() bool { return hub.count(func() int { return len(hub.unsubscribes) }) == 1 })
}
