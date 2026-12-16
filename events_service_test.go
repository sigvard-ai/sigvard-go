package sigvard

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testRunID = "3F2A0000-1111-2222-3333-444455556666"
const testRunWire = "3f2a0000111122223333444455556666"

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// nextOf reads the next item of a stream, failing the test after 5 seconds.
func nextOf[T any](t *testing.T, stream *Stream[T]) T {
	t.Helper()
	got := make(chan bool, 1)
	go func() { got <- stream.Next() }()
	select {
	case ok := <-got:
		if !ok {
			t.Fatalf("the stream ended: %v", stream.Err())
		}
		return stream.Current()
	case <-time.After(5 * time.Second):
		t.Fatal("no frame came")
		panic("unreachable")
	}
}

// endOf waits for a stream's end and answers its error.
func endOf[T any](t *testing.T, stream *Stream[T]) error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		for stream.Next() {
		}
		done <- stream.Err()
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("the stream did not end")
		return nil
	}
}

func TestLiveNegotiatesShakesHandsSubscribesAndTypesTheFrames(t *testing.T) {
	runs := newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	ctx := testContext(t)

	statuses, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer statuses.Close()
	token := fakeJWT(map[string]any{"orgId": "org1"})
	runs.set(func() {
		if len(runs.negotiations) != 1 || runs.negotiations[0] != token {
			t.Errorf("negotiate carried %v", runs.negotiations)
		}
		query, _ := url.ParseQuery(runs.socketQueries[0])
		if query.Get("access_token") != token || query.Get("id") != "ct-1" {
			t.Errorf("the socket's query was %q", runs.socketQueries[0])
		}
		if !slices.Equal(runs.subscribes, []string{"run:" + testRunWire + ":status"}) {
			t.Errorf("subscribed %v", runs.subscribes)
		}
	})

	runs.push("run:"+testRunWire+":status", map[string]any{"status": "failed", "failure": map[string]any{"code": "OOM", "message": "Out of memory"}})
	frame := nextOf(t, statuses)
	if frame.Status != RunStatusFailed || frame.Failure == nil || frame.Failure.Code != "OOM" {
		t.Fatalf("got %+v", frame)
	}

	// A second topic on the same hub shares the connection; {org} is the key's organization.
	sweeps, err := Subscribe(ctx, client.Events, TopicOrgSweeps)
	if err != nil {
		t.Fatal(err)
	}
	defer sweeps.Close()
	runs.push("org:org1:sweeps", []map[string]any{{"id": "s1"}})
	runs.push("run:"+testRunWire+":status", map[string]any{"status": "completed"})
	if got := nextOf(t, sweeps); len(got) != 1 {
		t.Fatalf("sweeps %+v", got)
	}
	if got := nextOf(t, statuses); got.Status != RunStatusCompleted {
		t.Fatalf("status %+v", got)
	}
	if n := runs.count(func() int { return len(runs.conns) }); n != 1 {
		t.Fatalf("%d connections to one hub", n)
	}
	eventually(t, "the client's pings", func() bool { return runs.count(func() int { return runs.pings }) > 0 })
}

func TestLiveOpensOneConnectionPerHubOnTheTopicsHub(t *testing.T) {
	runs, inference := newFakeHub(t), newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs, HubInference: inference})
	ctx := testContext(t)
	metrics, err := Subscribe(ctx, client.Events, TopicRunMetrics, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer metrics.Close()
	config, err := Subscribe(ctx, client.Events, TopicDeployConfig, "d1")
	if err != nil {
		t.Fatal(err)
	}
	defer config.Close()
	inference.push("deploy:d1:config", map[string]any{"deployId": "d1", "slug": "my-model", "models": []string{"my-model"}, "pendingSwap": true})
	runs.push("run:"+testRunWire+":metrics", map[string]any{"step": 12, "ts": 1.5, "values": map[string]float64{"train/loss": 0.25}})
	if got := nextOf(t, config); got.Slug != "my-model" || !got.PendingSwap {
		t.Fatalf("config %+v", got)
	}
	if got := nextOf(t, metrics); got.Step != 12 || got.Values["train/loss"] != 0.25 {
		t.Fatalf("metrics %+v", got)
	}
	if len(runs.openConns()) != 1 || len(inference.openConns()) != 1 {
		t.Fatal("not one connection per hub")
	}
	if open := client.Events.live().openHubs(); len(open) != 2 {
		t.Fatalf("open hubs %v", open)
	}
}

func TestLiveRefusesAWrongNumberOfIdsOrAnUnknownTopicBeforeConnecting(t *testing.T) {
	runs := newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	var invalidErr *InvalidRequestError
	if _, err := Subscribe(testContext(t), client.Events, TopicRunStatus); !errors.As(err, &invalidErr) {
		t.Fatalf("no id: %v", err)
	}
	if _, err := client.Events.SubscribeRaw(testContext(t), "run:{id}:nothing", "x"); !errors.As(err, &invalidErr) {
		t.Fatalf("unknown topic: %v", err)
	}
	if n := runs.count(func() int { return len(runs.negotiations) }); n != 0 {
		t.Fatalf("%d negotiations", n)
	}
}

func TestLiveTakesASilentHubAsLostReconnectsAndSubscribesAgain(t *testing.T) {
	runs := newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	ctx := testContext(t)
	stream, err := client.Events.SubscribeRaw(ctx, TopicRunStatus.Pattern, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	runs.set(func() { runs.silent = true })
	eventually(t, "a second negotiate", func() bool { return runs.count(func() int { return len(runs.negotiations) }) >= 2 })
	runs.set(func() { runs.silent = false })
	eventually(t, "the topic subscribed again", func() bool { return runs.count(func() int { return len(runs.subscribes) }) >= 2 })
	runs.push("run:"+testRunWire+":status", map[string]any{"status": "running"})
	if got := nextOf(t, stream); !strings.Contains(string(got), "running") {
		t.Fatalf("got %s", got)
	}
}

func TestLiveReconnectsWithAFreshTokenAfterTheHubClosesAndSubscribesEveryTopicAgain(t *testing.T) {
	runs := newFakeHub(t)
	var issued atomic.Int32
	source := func(context.Context) (string, error) {
		n := issued.Add(1)
		// Each token ends within the renewal margin, so every use asks for a fresh one.
		return fakeJWT(map[string]any{"orgId": "org1", "n": n, "exp": time.Now().Add(time.Minute).Unix()}), nil
	}
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs}, WithAccessToken(""), WithTokenSource(source))
	ctx := testContext(t)
	var reconnected atomic.Int32
	frames := make(chan string, 10)
	leave, err := On(ctx, client.Events, TopicRunEvents, []string{testRunID}, func(line ConsoleFrame, _ string) { frames <- line.Message },
		&OnOptions{OnReconnect: func() { reconnected.Add(1) }})
	if err != nil {
		t.Fatal(err)
	}
	defer leave()
	sweeps, err := Subscribe(ctx, client.Events, TopicOrgSweeps)
	if err != nil {
		t.Fatal(err)
	}
	defer sweeps.Close()

	runs.closeWith("The access token ended.", true)
	eventually(t, "the reconnect", func() bool { return reconnected.Load() == 1 })
	runs.set(func() {
		if len(runs.negotiations) != 2 || runs.negotiations[0] == runs.negotiations[1] {
			t.Errorf("the reconnect did not take a fresh token: %d negotiations", len(runs.negotiations))
		}
		want := []string{"run:" + testRunWire + ":events", "org:org1:sweeps"}
		got := runs.subscribes[2:]
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("subscribed again %v", got)
		}
	})
	runs.push("run:"+testRunWire+":events", map[string]any{"ts": 1, "level": "info", "message": "step 5"})
	select {
	case line := <-frames:
		if line != "step 5" {
			t.Fatalf("got %q", line)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no frame after the reconnect")
	}
}

func TestLiveRetriesAHubThatCannotBeReachedYet(t *testing.T) {
	runs := newFakeHub(t)
	runs.negotiateStatus = func(n int) int {
		if n < 3 {
			return http.StatusServiceUnavailable
		}
		return http.StatusOK
	}
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	stream, err := Subscribe(testContext(t), client.Events, TopicRunCost, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if n := runs.count(func() int { return len(runs.negotiations) }); n != 3 {
		t.Fatalf("%d negotiations", n)
	}
}

func TestLiveEndsForGoodOnTheConnectionLimitWithoutReconnecting(t *testing.T) {
	runs := newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	var failed atomic.Value
	stream, err := Subscribe(testContext(t), client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	leave, err := client.Events.On(testContext(t), TopicRunCost.Pattern, []string{testRunID}, func(json.RawMessage, string) {},
		&OnOptions{OnError: func(err error) { failed.Store(err) }})
	if err != nil {
		t.Fatal(err)
	}
	defer leave()
	runs.closeWith("Connection closed with an error. HubException: The organization already holds its 20 live connections by API key.", false)
	var limit *LiveConnectionLimitError
	if err := endOf(t, stream); !errors.As(err, &limit) || !strings.HasPrefix(limit.Message, "The organization already holds") {
		t.Fatalf("the stream ended with %v", err)
	}
	if err, _ := failed.Load().(error); !errors.As(err, &limit) {
		t.Fatalf("OnError heard %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	if n := runs.count(func() int { return len(runs.negotiations) }); n != 1 {
		t.Fatalf("%d negotiations: it reconnected", n)
	}
	// A later subscription starts afresh.
	again, err := Subscribe(testContext(t), client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	_ = again.Close()
}

func TestLiveRenewsARefusedTokenOnceThenEndsWithAuthenticationError(t *testing.T) {
	runs := newFakeHub(t)
	runs.negotiateStatus = func(int) int { return http.StatusUnauthorized }
	var issued atomic.Int32
	source := func(context.Context) (string, error) {
		return fakeJWT(map[string]any{"orgId": "org1", "n": issued.Add(1)}), nil
	}
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs}, WithAccessToken(""), WithTokenSource(source))
	_, err := Subscribe(testContext(t), client.Events, TopicRunStatus, testRunID)
	var authentication *AuthenticationError
	if !errors.As(err, &authentication) {
		t.Fatalf("got %v", err)
	}
	runs.set(func() {
		if len(runs.negotiations) != 2 || runs.negotiations[0] == runs.negotiations[1] {
			t.Errorf("negotiations %d, renewed %v", len(runs.negotiations), len(runs.negotiations) == 2 && runs.negotiations[0] != runs.negotiations[1])
		}
	})
}

func TestLiveEndsWithAuthenticationErrorWhenNoTokenCanBeHad(t *testing.T) {
	runs := newFakeHub(t)
	source := func(context.Context) (string, error) { return "", errors.New("the token server said no") }
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs}, WithAccessToken(""), WithTokenSource(source))
	_, err := client.Events.SubscribeRaw(testContext(t), TopicPlatformStatus.Pattern)
	var authentication *AuthenticationError
	if !errors.As(err, &authentication) || !strings.Contains(errors.Unwrap(authentication.ErrorInfo).Error(), "said no") {
		t.Fatalf("got %v", err)
	}
	if n := runs.count(func() int { return len(runs.negotiations) }); n != 0 {
		t.Fatalf("%d negotiations", n)
	}
}

func TestLiveRefusesATopicTheKeyMayNotReadAndKeepsTheConnectionForTheOthers(t *testing.T) {
	runs := newFakeHub(t)
	runs.refused["run:"+testRunWire+":cost"] = true
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	ctx := testContext(t)
	statuses, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer statuses.Close()
	_, err = Subscribe(ctx, client.Events, TopicRunCost, testRunID)
	var denied *PermissionDeniedError
	if !errors.As(err, &denied) || denied.Message != "Not allowed to subscribe to 'run:"+testRunWire+":cost'." {
		t.Fatalf("got %v", err)
	}
	runs.push("run:"+testRunWire+":status", map[string]any{"status": "running"})
	if got := nextOf(t, statuses); got.Status != RunStatusRunning {
		t.Fatalf("got %+v", got)
	}
	if len(runs.openConns()) != 1 {
		t.Fatal("the connection was dropped")
	}
}

func TestLiveUnsubscribesTheLastListenerAndClosesTheConnectionWithTheLastTopic(t *testing.T) {
	runs := newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	ctx := testContext(t)
	first, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	if n := runs.count(func() int { return len(runs.subscribes) }); n != 1 {
		t.Fatalf("%d subscribes for one topic", n)
	}
	runs.push("run:"+testRunWire+":status", map[string]any{"status": "running"})
	nextOf(t, first)
	nextOf(t, second)
	_ = first.Close()
	if n := runs.count(func() int { return len(runs.unsubscribes) }); n != 0 {
		t.Fatal("unsubscribed while a listener remained")
	}
	if len(runs.openConns()) != 1 {
		t.Fatal("closed while a listener remained")
	}
	_ = second.Close()
	runs.set(func() {
		if !slices.Equal(runs.unsubscribes, []string{"run:" + testRunWire + ":status"}) {
			t.Errorf("unsubscribed %v", runs.unsubscribes)
		}
	})
	eventually(t, "the connection's close", func() bool { return len(runs.openConns()) == 0 })
	time.Sleep(100 * time.Millisecond)
	if n := runs.count(func() int { return len(runs.negotiations) }); n != 1 {
		t.Fatalf("%d negotiations: it reconnected with nothing to hold", n)
	}
	// A new subscription opens a new connection.
	third, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	_ = third.Close()
}

func TestLiveFollowsTheWholeOrganizationAsOneTaggedStream(t *testing.T) {
	runs, inference := newFakeHub(t), newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs, HubInference: inference})
	events, err := client.Events.Organization(testContext(t))
	if err != nil {
		t.Fatal(err)
	}
	defer events.Close()
	runs.set(func() {
		inference.set(func() {
			if !slices.Equal(runs.subscribes, []string{"org:org1:events"}) || !slices.Equal(inference.subscribes, []string{"org:org1:events"}) {
				t.Errorf("subscribed %v and %v", runs.subscribes, inference.subscribes)
			}
		})
	})
	runs.push("org:org1:events", map[string]any{"topics": []string{"org:org1:sweeps"}, "runs": []string{"status"}})
	first := nextOf(t, events)
	if frame, ok := first.Payload.(OrganizationEventsFrame); !ok || first.Pattern != TopicOrgEvents.Pattern || frame.Runs[0] != "status" {
		t.Fatalf("first %+v", first)
	}
	runs.push("run:abc:status", map[string]any{"status": "running"})
	runs.push("run:abc:vram", map[string]any{"used": 1}) // not forwarded by the organization's events
	inference.push("org:org1:pulse", []map[string]any{{"deployId": "d1"}})
	// The two hubs are separate connections, so the run status and the pulse may come in either order.
	var status, pulse bool
	for range 2 {
		got := nextOf(t, events)
		if frame, ok := got.Payload.(RunStatusFrame); ok && got.Topic == "run:abc:status" && frame.Status == RunStatusRunning && !status {
			status = true
		} else if pulses, ok := got.Payload.([]DeployPulseView); ok && got.Pattern == TopicOrgPulse.Pattern && len(pulses) == 1 && !pulse {
			pulse = true
		} else {
			t.Fatalf("unexpected %+v", got)
		}
	}
	// One hub keeps its order: a forwarded vram frame would come before this status.
	runs.push("run:abc:status", map[string]any{"status": "completed"})
	if last := nextOf(t, events); last.Topic != "run:abc:status" {
		t.Fatalf("the vram frame was forwarded: %+v", last)
	}
}

func TestLiveKeepsTheOrganizationsEventsOfTheHubTheKeyMayRead(t *testing.T) {
	runs, inference := newFakeHub(t), newFakeHub(t)
	inference.refused["org:org1:events"] = true
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs, HubInference: inference})
	events, err := client.Events.Organization(testContext(t))
	if err != nil {
		t.Fatal(err)
	}
	defer events.Close()
	runs.push("run:abc:metrics", map[string]any{"step": 3})
	if got := nextOf(t, events); got.Pattern != TopicRunMetrics.Pattern {
		t.Fatalf("got %+v", got)
	}

	runs.set(func() { runs.refused["org:org1:events"] = true })
	other := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs, HubInference: inference})
	var denied *PermissionDeniedError
	if _, err := other.Events.Organization(testContext(t)); !errors.As(err, &denied) {
		t.Fatalf("neither hub readable: %v", err)
	}
}

func TestLiveGivesAWaitItsSignalAndLetsItPollWhereTheTopicCannotBeFollowed(t *testing.T) {
	runs := newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	var status atomic.Value
	status.Store("running")
	var reads atomic.Int32
	spec := WaitSpec[string]{
		Read: func(context.Context) (string, error) {
			reads.Add(1)
			return status.Load().(string), nil
		},
		Done:            func(s string) bool { return s == "completed" },
		Describe:        "run 3f2a",
		Subscribe:       client.topicChanges(TopicRunStatus.Pattern, testRunID),
		PollInterval:    time.Minute,
		MaxPollInterval: time.Minute,
	}
	done := make(chan error, 1)
	go func() {
		_, err := WaitFor(testContext(t), spec)
		done <- err
	}()
	eventually(t, "the wait's subscription", func() bool { return runs.count(func() int { return len(runs.subscribes) }) == 1 })
	status.Store("completed")
	runs.push("run:"+testRunWire+":status", map[string]any{"status": "completed"})
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the push did not wake the wait")
	}
	eventually(t, "the wait's unsubscribe", func() bool { return runs.count(func() int { return len(runs.unsubscribes) }) == 1 })

	// A topic the key may not read: the wait polls.
	runs.set(func() { runs.refused["run:"+testRunWire+":cost"] = true })
	stop, err := client.topicChanges(TopicRunCost.Pattern, testRunID)(testContext(t), func() { t.Error("changed called for a refused topic") })
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "the refused subscribe", func() bool { return runs.count(func() int { return len(runs.subscribes) }) == 2 })
	time.Sleep(50 * time.Millisecond)
	stop()
}

func TestLiveClosesEveryConnectionWithTheClient(t *testing.T) {
	runs, inference := newFakeHub(t), newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs, HubInference: inference})
	ctx := testContext(t)
	statuses, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	var ended sync.WaitGroup
	ended.Add(1)
	leave, err := client.Events.On(ctx, TopicOrgDeploys.Pattern, nil, func(json.RawMessage, string) {}, &OnOptions{OnEnd: ended.Done})
	if err != nil {
		t.Fatal(err)
	}
	defer leave()
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if err := endOf(t, statuses); err != nil {
		t.Fatalf("the stream ended with %v", err)
	}
	ended.Wait()
	eventually(t, "both sockets closed", func() bool { return len(runs.openConns()) == 0 && len(inference.openConns()) == 0 })
	// The client can subscribe again afterwards.
	again, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	_ = again.Close()
}

func TestLiveStreamEndsWithItsContext(t *testing.T) {
	runs := newFakeHub(t)
	client := newLiveClient(t, map[LiveHub]*fakeHub{HubRuns: runs})
	ctx, cancel := context.WithCancel(context.Background())
	stream, err := Subscribe(ctx, client.Events, TopicRunStatus, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := endOf(t, stream); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	eventually(t, "the unsubscribe", func() bool { return runs.count(func() int { return len(runs.unsubscribes) }) == 1 })
}
