package sigvard

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
)

func countingStream(ctx context.Context, n int, end error) (*Stream[int], *int) {
	closes := 0
	next := 0
	return NewStream(ctx, func(ctx context.Context) (int, error) {
		if next >= n {
			if end == nil {
				<-ctx.Done()
				return 0, ctx.Err()
			}
			return 0, end
		}
		next++
		return next, nil
	}, func() error { closes++; return nil }), &closes
}

func TestStreamReadsUntilItsEnd(t *testing.T) {
	stream, closes := countingStream(context.Background(), 3, io.EOF)
	var seen []int
	for stream.Next() {
		seen = append(seen, stream.Current())
	}
	if !slices.Equal(seen, []int{1, 2, 3}) || stream.Err() != nil {
		t.Fatalf("seen %v, err %v", seen, stream.Err())
	}
	_ = stream.Close()
	_ = stream.Close()
	mustEqual(t, *closes, 1, "closes")
}

func TestStreamAnswersTheErrorThatEndedIt(t *testing.T) {
	failure := errors.New("lost")
	stream, _ := countingStream(context.Background(), 1, failure)
	var seen []int
	var last error
	for item, err := range stream.All() {
		if err != nil {
			last = err
			break
		}
		seen = append(seen, item)
	}
	if !slices.Equal(seen, []int{1}) || !errors.Is(last, failure) {
		t.Fatalf("seen %v, err %v", seen, last)
	}
}

func TestStreamAllClosesWhenTheLoopStops(t *testing.T) {
	stream, closes := countingStream(context.Background(), 10, nil)
	for item := range stream.All() {
		if item == 2 {
			break
		}
	}
	mustEqual(t, *closes, 1, "closes")
	if stream.Next() {
		t.Fatal("a closed stream reads on")
	}
}

func TestStreamEndsQuietlyWhenClosedAndWithCanceledErrorWhenItsContextEnds(t *testing.T) {
	stream, _ := countingStream(context.Background(), 0, nil)
	_ = stream.Close()
	if stream.Next() || stream.Err() != nil {
		t.Fatalf("closed: err %v", stream.Err())
	}

	ctx, cancel := context.WithCancel(context.Background())
	stream, _ = countingStream(ctx, 0, nil)
	cancel()
	if stream.Next() || !errors.Is(stream.Err(), context.Canceled) {
		t.Fatalf("cancelled: err %v", stream.Err())
	}
}
