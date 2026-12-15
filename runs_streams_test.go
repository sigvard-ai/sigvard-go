package sigvard

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// The Go form of the TypeScript SDK's test/trainingStreams.test.ts (roadmap item F50.5): waits and streams that follow
// the live channel.

// runsSeries answers a stored series of the run's metrics with a point per step.
func runsSeries(name string, steps ...int) map[string]any {
	points := make([]any, len(steps))
	for i, step := range steps {
		points[i] = map[string]any{"step": step, "value": float64(step) / 10, "wallTime": fmt.Sprintf("2026-12-14T10:00:0%dZ", step)}
	}
	return map[string]any{"runId": testRunID, "name": name, "points": points}
}

// runsLine answers a stored console line written at the given second.
func runsLine(second int, message string) map[string]any {
	return map[string]any{"timestamp": fmt.Sprintf("2026-12-14T10:00:0%dZ", second), "level": "info", "message": message}
}

// runsQueries answers the queries of the calls whose path ends with suffix, decoded.
func runsQueries(api *fakeAPI, suffix string) []string {
	var queries []string
	for _, call := range api.callsTo(suffix) {
		query, _ := url.QueryUnescape(call.query)
		queries = append(queries, query)
	}
	return queries
}

// runsCollector reads a stream in the background and keeps what it gave.
type runsCollector[T any] struct {
	mu    sync.Mutex
	items []T
	done  chan error
}

func runsCollect[T any](stream *Stream[T]) *runsCollector[T] {
	c := &runsCollector[T]{done: make(chan error, 1)}
	go func() {
		for stream.Next() {
			c.mu.Lock()
			c.items = append(c.items, stream.Current())
			c.mu.Unlock()
		}
		c.done <- stream.Err()
	}()
	return c
}

func (c *runsCollector[T]) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

func (c *runsCollector[T]) all() []T {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]T(nil), c.items...)
}

// end waits up to 10 seconds for the stream to end and answers its error.
func (c *runsCollector[T]) end(t *testing.T) error {
	t.Helper()
	select {
	case err := <-c.done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the stream did not end")
		return nil
	}
}

func TestRunsWaitForReadsTheRunAgainOnEveryPushOfItsStatus(t *testing.T) {
	api, hubs, client := runsClient(t, map[string][]fakeAnswer{
		// The first read, the read once the hub confirmed the subscription, then the read the push asks for.
		"GET /api/runs/" + testRunID: {okAnswer(map[string]any{"id": testRunID, "status": "running"}),
			okAnswer(map[string]any{"id": testRunID, "status": "running"}), okAnswer(map[string]any{"id": testRunID, "status": "completed"})},
	})
	runs := hubs[HubRuns]
	done := make(chan error, 1)
	var answered *RunDetailView
	go func() {
		run, err := client.Runs.WaitFor(testContext(t), testRunID, &RunWaitOptions{PollInterval: time.Minute, MaxPollInterval: time.Minute})
		answered = run
		done <- err
	}()
	eventually(t, "the subscription", func() bool { return runs.count(func() int { return len(runs.subscribes) }) == 1 })
	eventually(t, "the read on the confirmation", func() bool { return len(api.callsTo("/runs/"+testRunID)) == 2 })
	runs.set(func() { mustEqual(t, runs.subscribes[0], "run:"+testRunWire+":status", "topic") })
	runs.push("run:"+testRunWire+":status", map[string]any{"status": "completed"})
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the wait did not read the run again on the push")
	}
	mustEqual(t, answered.Status, RunStatusCompleted, "status")
	eventually(t, "the unsubscribe", func() bool { return runs.count(func() int { return len(runs.unsubscribes) }) == 1 })
}

func TestRunsMetricsReadHistoryFollowPushesReadTheGapAfterAReconnectAndEndWithTheRun(t *testing.T) {
	api, hubs, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/" + testRunID + "/metrics": {
			okAnswer([]any{runsSeries("train/loss", 1, 2), runsSeries("eval/loss", 2)}),
			okAnswer([]any{runsSeries("train/loss", 3, 4)}),
			okAnswer([]any{runsSeries("train/loss", 4, 5)}),
		},
		"GET /api/runs/" + testRunID: {okAnswer(map[string]any{"id": testRunID, "status": "running"})},
	})
	runs := hubs[HubRuns]
	metrics := client.Runs.Metrics(testContext(t), testRunID, &RunMetricsOptions{Names: []string{"train/loss"}})
	defer metrics.Close()
	seen := runsCollect(metrics)
	eventually(t, "both subscriptions", func() bool { return runs.count(func() int { return len(runs.subscribes) }) == 2 })
	runs.set(func() {
		mustEqual(t, strings.Join(runs.subscribes, ","), "run:"+testRunWire+":metrics,run:"+testRunWire+":status", "topics")
	})
	eventually(t, "the history", func() bool { return seen.count() == 2 })

	runs.push("run:"+testRunWire+":metrics", map[string]any{"step": 2, "ts": 1_765_000_000, "values": map[string]any{"train/loss": 0.2}})
	runs.push("run:"+testRunWire+":metrics", map[string]any{"step": 3, "ts": 1_765_000_001, "values": map[string]any{"train/loss": 0.3, "eval/loss": 0.9}})
	eventually(t, "the pushed step", func() bool { return seen.count() == 3 })

	runs.closeWith("The connection was lost.", true)
	eventually(t, "the gap after the reconnect", func() bool { return seen.count() >= 4 })
	queries := runsQueries(api, "/metrics")
	mustEqual(t, strings.Join(queries[:2], " "), "since_step=0 since_step=3", "history, then the gap")

	eventually(t, "both topics again", func() bool { return runs.count(func() int { return len(runs.subscribes) }) == 4 })
	runs.push("run:"+testRunWire+":status", map[string]any{"status": "completed"})
	if err := seen.end(t); err != nil {
		t.Fatal(err)
	}
	var steps []string
	for _, point := range seen.all() {
		mustEqual(t, point.Name, "train/loss", "series")
		steps = append(steps, fmt.Sprint(point.Step))
	}
	mustEqual(t, strings.Join(steps, ","), "1,2,3,4,5", "steps")
	mustEqual(t, seen.all()[2].WallTime, time.Unix(1_765_000_001, 0).UTC().Format("2006-01-02T15:04:05.000Z07:00"), "time of a pushed step")
	eventually(t, "both unsubscribes", func() bool { return runs.count(func() int { return len(runs.unsubscribes) }) == 2 })
}

func TestRunsMetricsReadTheHistoryOnlyAndEndAtOnceForARunThatEnded(t *testing.T) {
	_, hubs, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/" + testRunID + "/metrics": {okAnswer([]any{runsSeries("train/loss", 1, 2)})},
		"GET /api/runs/" + testRunID:              {okAnswer(map[string]any{"id": testRunID, "status": "completed"})},
	})
	ctx := testContext(t)
	history, err := Collect(client.Runs.Metrics(ctx, testRunID, &RunMetricsOptions{HistoryOnly: true}).All(), 0)
	if err != nil {
		t.Fatal(err)
	}
	mustLen(t, history, 2, "history")
	mustEqual(t, hubs[HubRuns].count(func() int { return len(hubs[HubRuns].negotiations) }), 0, "connections for the history only")

	ended, err := Collect(client.Runs.Metrics(ctx, testRunID, nil).All(), 0)
	if err != nil {
		t.Fatal(err)
	}
	mustLen(t, ended, 2, "points of a run that ended")
}

func TestRunsEventsGiveTheLatestLinesThenPollWhereTheTopicIsRefusedUntilTheRunEnds(t *testing.T) {
	api, hubs, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/" + testRunID + "/events": {
			okAnswer([]any{runsLine(2, "b"), runsLine(1, "a")}),
			okAnswer([]any{runsLine(3, "c"), runsLine(2, "b")}),
			okAnswer([]any{runsLine(4, "d"), runsLine(3, "c")}),
		},
		"GET /api/runs/" + testRunID: {okAnswer(map[string]any{"id": testRunID, "status": "running"}),
			okAnswer(map[string]any{"id": testRunID, "status": "running"}), okAnswer(map[string]any{"id": testRunID, "status": "completed"})},
	})
	hubs[HubRuns].set(func() { hubs[HubRuns].refused["run:"+testRunWire+":events"] = true })
	lines, err := Collect(client.Runs.Events(testContext(t), testRunID, &RunEventsOptions{Tail: 2, PollInterval: time.Millisecond}).All(), 0)
	if err != nil {
		t.Fatal(err)
	}
	var messages []string
	for _, line := range lines {
		messages = append(messages, line.Message)
	}
	mustEqual(t, strings.Join(messages, ","), "a,b,c,d", "lines")
	mustEqual(t, strings.Join(runsQueries(api, "/events"), " "),
		"limit=2 limit=1000&since=2026-12-14T10:00:02Z limit=1000&since=2026-12-14T10:00:03Z", "reads")
}

func TestRunsEventsStopReadingAtTheCallersCancelNeverTheRun(t *testing.T) {
	api, hubs, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/" + testRunID + "/events": {okAnswer([]any{})},
		"GET /api/runs/" + testRunID:             {okAnswer(map[string]any{"id": testRunID, "status": "running"})},
	})
	hubs[HubRuns].set(func() { hubs[HubRuns].refused["run:"+testRunWire+":events"] = true })
	ctx, cancel := context.WithCancel(testContext(t))
	seen := runsCollect(client.Runs.Events(ctx, testRunID, &RunEventsOptions{PollInterval: 5 * time.Millisecond}))
	eventually(t, "a few reads", func() bool { return len(api.allCalls()) >= 3 })
	cancel()
	var canceled *CanceledError
	if err := seen.end(t); !errors.As(err, &canceled) || !errors.Is(err, context.Canceled) {
		t.Fatalf("want a CanceledError, got %T %v", err, err)
	}
	for _, call := range api.allCalls() {
		if call.method != "GET" {
			t.Fatalf("the stream wrote %s %s", call.method, call.path)
		}
	}
}

func TestRunsEventPagesReadTheConsoleBackwardsWithoutRepeatingTheBoundaryLine(t *testing.T) {
	api, _, client := runsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/" + testRunID + "/events": {
			okAnswer([]any{runsLine(5, "e"), runsLine(4, "d")}),
			okAnswer([]any{runsLine(4, "d"), runsLine(3, "c")}),
			okAnswer([]any{runsLine(3, "c")}),
		},
	})
	lines, err := Collect(client.Runs.EventPages(testRunID, 2).All(testContext(t)), 0)
	if err != nil {
		t.Fatal(err)
	}
	var messages []string
	for _, line := range lines {
		messages = append(messages, line.Message)
	}
	mustEqual(t, strings.Join(messages, ","), "e,d,c", "lines")
	mustEqual(t, strings.Join(runsQueries(api, "/events"), " "),
		"limit=2 limit=2&until=2026-12-14T10:00:04Z limit=2&until=2026-12-14T10:00:03Z", "reads")
}

func TestPlannerRequirementsWaitForFollowsTheTopicNamedByTheirDatasetModelAndInput(t *testing.T) {
	asked := map[string]any{"id": "rq1", "status": "Waiting", "datasetId": "ds1", "modelId": "m1", "inputSha256": "abc"}
	readyView := map[string]any{"id": "rq1", "status": "Ready", "datasetId": "ds1", "modelId": "m1", "inputSha256": "abc"}
	api, hubs, client := runsClient(t, map[string][]fakeAnswer{"GET /api/requirements/rq1": {okAnswer(asked), okAnswer(asked), okAnswer(readyView)}})
	requirements := hubs[HubRequirements]
	done := make(chan error, 1)
	go func() {
		_, err := client.Planner.Requirements.WaitFor(testContext(t), "rq1",
			&RequirementsWaitOptions{PollInterval: time.Minute, MaxPollInterval: time.Minute})
		done <- err
	}()
	eventually(t, "the subscription", func() bool { return requirements.count(func() int { return len(requirements.subscribes) }) == 1 })
	eventually(t, "the read on the confirmation", func() bool { return len(api.callsTo("/requirements/rq1")) == 2 })
	topic := "requirements:org1:ds1:m1:abc"
	requirements.set(func() { mustEqual(t, requirements.subscribes[0], topic, "topic") })
	requirements.push(topic, readyView)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the wait did not read the requirements again on the push")
	}
}
