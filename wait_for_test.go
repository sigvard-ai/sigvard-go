package sigvard

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"
)

type waitedRun struct{ status string }

func waitedRunSpec(statuses ...string) (WaitSpec[waitedRun], *int) {
	reads := 0
	var mu sync.Mutex
	return WaitSpec[waitedRun]{
		Read: func(context.Context) (waitedRun, error) {
			mu.Lock()
			defer mu.Unlock()
			status := statuses[min(reads, len(statuses)-1)]
			reads++
			return waitedRun{status}, nil
		},
		Done:            func(r waitedRun) bool { return r.status == "completed" },
		Ended:           func(r waitedRun) bool { return r.status == "failed" || r.status == "cancelled" },
		Status:          func(r waitedRun) string { return r.status },
		Describe:        "run r1",
		PollInterval:    time.Millisecond,
		MaxPollInterval: 2 * time.Millisecond,
	}, &reads
}

func TestWaitForReadsAtOnceAndAnswersTheObjectWhenDone(t *testing.T) {
	spec, reads := waitedRunSpec("completed")
	run, err := WaitFor(context.Background(), spec)
	if err != nil || run.status != "completed" || *reads != 1 {
		t.Fatalf("run %v, reads %d, err %v", run, *reads, err)
	}
}

func TestWaitForPollsUntilDoneAndReportsEveryState(t *testing.T) {
	spec, _ := waitedRunSpec("queued", "running", "completed")
	var seen []string
	spec.OnUpdate = func(r waitedRun) { seen = append(seen, r.status) }
	if _, err := WaitFor(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(seen, []string{"queued", "running", "completed"}) {
		t.Fatalf("seen %v", seen)
	}
}

func TestWaitForAnswersUnexpectedStatusErrorWithTheObject(t *testing.T) {
	spec, _ := waitedRunSpec("running", "failed")
	_, err := WaitFor(context.Background(), spec)
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) {
		t.Fatalf("got %T %v", err, err)
	}
	mustEqual(t, unexpected.ObjectStatus, "failed", "status")
	mustEqual(t, unexpected.Object.(waitedRun).status, "failed", "object")
	mustEqual(t, unexpected.Message, "run r1 ended as failed.", "message")
}

func TestWaitForGivesUpAtTheDeadlineAndAtCancellation(t *testing.T) {
	spec, _ := waitedRunSpec("running")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := WaitFor(ctx, spec)
	var timeout *TimeoutError
	if !errors.As(err, &timeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline: %T %v", err, err)
	}

	spec, _ = waitedRunSpec("running")
	ctx, cancel = context.WithCancel(context.Background())
	time.AfterFunc(10*time.Millisecond, cancel)
	_, err = WaitFor(ctx, spec)
	var canceled *CanceledError
	if !errors.As(err, &canceled) || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %T %v", err, err)
	}
}

func TestWaitForReadsAgainAsSoonAsALivePushComesAndStopsListening(t *testing.T) {
	spec, _ := waitedRunSpec("running", "completed")
	spec.PollInterval, spec.MaxPollInterval = time.Minute, time.Minute
	pushed := make(chan func(), 1)
	stopped := false
	spec.Subscribe = func(_ context.Context, changed func()) (func(), error) {
		pushed <- changed
		return func() { stopped = true }, nil
	}
	done := make(chan error, 1)
	go func() {
		_, err := WaitFor(context.Background(), spec)
		done <- err
	}()
	changed := <-pushed
	time.Sleep(5 * time.Millisecond)
	changed()
	select {
	case err := <-done:
		if err != nil || !stopped {
			t.Fatalf("err %v, stopped %v", err, stopped)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the push did not wake the wait")
	}
}

func TestWaitForAnswersAReadsError(t *testing.T) {
	failure := errors.New("boom")
	_, err := WaitFor(context.Background(), WaitSpec[int]{
		Read: func(context.Context) (int, error) { return 0, failure },
		Done: func(int) bool { return true },
	})
	if !errors.Is(err, failure) {
		t.Fatalf("got %v", err)
	}
}
