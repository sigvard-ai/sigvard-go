package sigvard

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// The Go form of the sweeps parts of the TypeScript SDK's test/training.test.ts (roadmap item F50.5).

func TestSweepsNameTheCapAndTheDeadlineAtCreateAndTheCardAtStart(t *testing.T) {
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"POST /api/sweeps":             {okAnswer(map[string]any{"id": "s1", "status": "planning"})},
		"POST /api/sweeps/s1/start":    {okAnswer(map[string]any{"id": "s1", "status": "running"})},
		"POST /api/sweeps/s1/forecast": {okAnswer(map[string]any{"scenarios": []any{}})},
		"POST /api/sweeps/s1/stop":     {okAnswer(nil)},
	})
	ctx := context.Background()
	_, err := client.Sweeps.Create(ctx, CreateSweepInput{BaseRunID: "r1", NoDeadline: true})
	mustRefuse(t, err, "capUsd")
	_, err = client.Sweeps.Create(ctx, CreateSweepInput{BaseRunID: "r1", CapUsd: Ptr(30.0)})
	mustRefuse(t, err, "deadlineHours")
	_, err = client.Sweeps.Start(ctx, "s1", StartSweepRequest{})
	mustRefuse(t, err, "card")
	mustLen(t, resultsSeen(api), 0, "calls before the limits are named")

	card := &SweepCard{OfferID: Ptr("o1"), PricePerHour: Ptr(1.0), DiskBytes: 1, GPUCount: 1, VRAMBytes: 1}
	if _, err := client.Sweeps.Create(ctx, CreateSweepInput{BaseRunID: "r1", CapUsd: Ptr(30.0), NoDeadline: true, Trials: Ptr(4)}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Sweeps.Forecast(ctx, "s1", card); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Sweeps.Start(ctx, "s1", StartSweepRequest{Card: card}); err != nil {
		t.Fatal(err)
	}
	if err := client.Sweeps.Stop(ctx, "s1"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Sweeps.Create(ctx, CreateSweepInput{BaseRunID: "r1", CapUsd: Ptr(30.0), DeadlineHours: Ptr(12.0)}); err != nil {
		t.Fatal(err)
	}
	seen := resultsSeen(api)
	mustLines(t, resultsRoutes(seen), []string{
		"POST /sweeps", "POST /sweeps/s1/forecast", "POST /sweeps/s1/start", "POST /sweeps/s1/stop", "POST /sweeps",
	})
	creates := api.callsTo("/api/sweeps")
	mustSameJSON(t, creates[0].body, `{"baseRunId":"r1","capUsd":30,"deadlineHours":null,"trials":4}`)
	mustSameJSON(t, creates[1].body, `{"baseRunId":"r1","capUsd":30,"deadlineHours":12}`)
	if !strings.Contains(seen[2], `"offerId":"o1"`) {
		t.Fatalf("the start carries the card: %s", seen[2])
	}
}

func TestSweepsWaitForANormalEndAndRefuseAFailedOne(t *testing.T) {
	_, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/sweeps/s1": {okAnswer(map[string]any{"id": "s1", "status": "running"}), okAnswer(map[string]any{"id": "s1", "status": "cap_reached"})},
		"GET /api/sweeps/s2": {okAnswer(map[string]any{"id": "s2", "status": "failed"})},
		"GET /api/sweeps/s3": {okAnswer(map[string]any{"id": "s3", "status": "running"})},
	})
	ctx := context.Background()
	fast := &SweepWaitOptions{PollInterval: fastPoll, MaxPollInterval: fastMaxPoll}
	sweep, err := client.Sweeps.WaitFor(ctx, "s1", fast)
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, sweep.Status, "cap_reached", "a normal end")
	_, err = client.Sweeps.WaitFor(ctx, "s2", fast)
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) || !strings.Contains(err.Error(), "ended as failed") {
		t.Fatalf("a failed sweep: %T %v", err, err)
	}
	running, err := client.Sweeps.WaitFor(ctx, "s3", &SweepWaitOptions{Until: []string{"running"}, PollInterval: fastPoll})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, running.Status, "running", "a status named")
}
