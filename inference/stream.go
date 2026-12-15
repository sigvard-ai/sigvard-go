package inference

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"sync"
)

// errStreamClosed is why a stream's context ends when its reader closes it.
var errStreamClosed = errors.New("inference: the stream was closed")

// Stream is a streamed answer of an endpoint: its chunks in the order they were written, ending at the stream's
// [DONE]. It holds the connection open: close it when it is no longer read.
//
//	stream, err := client.Chat.Completions.CreateStream(ctx, params)
//	if err != nil {
//		return err
//	}
//	defer stream.Close()
//	for stream.Next() {
//		fmt.Print(stream.Current().Choices[0].Delta.Content)
//	}
//	if err := stream.Err(); err != nil {
//		return err
//	}
//
// or `for chunk, err := range stream.All()`. An error the endpoint writes inside the stream ends it with that error
// (an invalid request, a rate limit, ...); a stream that breaks ends with a connection error. A stream is never tried
// again.
type Stream[T any] struct {
	// callerCtx is the caller's context; ctx ends with it, with Close and with the stream's start timer.
	callerCtx   context.Context
	ctx         context.Context
	cancel      context.CancelCauseFunc
	body        io.ReadCloser
	events      *eventReader
	operationID string
	requestID   string
	fail        func(*Error) error
	closeOnce   sync.Once
	current     T
	err         error
	done        bool
}

func newStream[T any](callerCtx, ctx context.Context, cancel context.CancelCauseFunc, body io.ReadCloser, operationID,
	requestID string, fail func(*Error) error) *Stream[T] {
	return &Stream[T]{callerCtx: callerCtx, ctx: ctx, cancel: cancel, body: body, events: newEventReader(body),
		operationID: operationID, requestID: requestID, fail: fail}
}

// RequestID is the platform's id of the call (X-Sigvard-Request), for the endpoint's request journal.
func (s *Stream[T]) RequestID() string {
	return s.requestID
}

// Next reads the next chunk; false at the stream's end, after an error (see Err) or once closed.
func (s *Stream[T]) Next() bool {
	if s.done || errors.Is(context.Cause(s.ctx), errStreamClosed) {
		s.done = true
		var zero T
		s.current = zero
		return false
	}
	chunk, failure := s.read()
	if failure != nil || s.done {
		var zero T
		s.current = zero
		s.done = true
		if failure != nil {
			s.err = s.fail(failure)
		}
		s.Close()
		return false
	}
	s.current = chunk
	return true
}

// read answers the next chunk, or marks the stream done at its end.
func (s *Stream[T]) read() (T, *Error) {
	var zero T
	data, err := s.events.next()
	if err != nil {
		if errors.Is(context.Cause(s.ctx), errStreamClosed) {
			s.done = true
			return zero, nil
		}
		if s.callerCtx.Err() != nil {
			return zero, contextFailure(s.callerCtx, s.operationID, "The stream")
		}
		if errors.Is(err, io.EOF) {
			s.done = true
			return zero, nil
		}
		return zero, &Error{Kind: KindConnection, Message: "The stream broke before it ended.", OperationID: s.operationID,
			RequestID: s.requestID, MayHaveApplied: true, Cause: err}
	}
	if data == "[DONE]" {
		s.done = true
		return zero, nil
	}
	var probe struct {
		Error   json.RawMessage `json:"error"`
		Choices json.RawMessage `json:"choices"`
	}
	if err := json.Unmarshal([]byte(data), &probe); err != nil {
		return zero, &Error{Kind: KindServer, Message: "The endpoint wrote a chunk that is not JSON.", OperationID: s.operationID,
			RequestID: s.requestID, Cause: err}
	}
	if len(probe.Error) > 0 && string(probe.Error) != "null" && len(probe.Choices) == 0 {
		return zero, errorFromAnswer(0, []byte(data), 0, s.requestID, s.operationID)
	}
	var chunk T
	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		return zero, &Error{Kind: KindServer, Message: "The endpoint wrote a chunk of another shape.", OperationID: s.operationID,
			RequestID: s.requestID, Cause: err}
	}
	return chunk, nil
}

// Current answers the chunk Next read.
func (s *Stream[T]) Current() T {
	return s.current
}

// Err answers what ended the stream: nil when it reached its end or was closed.
func (s *Stream[T]) Err() error {
	return s.err
}

// Close stops reading and closes the connection. It may be called more than once, and from another goroutine while
// Next waits.
func (s *Stream[T]) Close() error {
	s.closeOnce.Do(func() {
		s.cancel(errStreamClosed)
		_ = s.body.Close()
	})
	return nil
}

// All answers the chunks as an iterator; a failure ends it with the error. Stopping the loop closes the stream.
func (s *Stream[T]) All() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		defer s.Close()
		for s.Next() {
			if !yield(s.Current(), nil) {
				return
			}
		}
		if err := s.Err(); err != nil {
			var zero T
			yield(zero, err)
		}
	}
}
