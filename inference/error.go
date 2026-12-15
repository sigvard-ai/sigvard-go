package inference

import (
	"context"
	"strings"
	"time"
)

// Error is what a call of this package answers when it fails, unless the client was made with an error mapper (the
// Sigvard client's Inference.Client makes it with one that answers the SDK's error classes, which carry this Error as
// their cause). It never holds the endpoint's key.
type Error struct {
	// Kind is the class of the failure.
	Kind ErrorKind
	// Code is the host's code (`model_not_found`, `rate_limited`, ...), or the OpenAI error type when no code came.
	Code string
	// Message is the host's sentence, or what the client says went wrong.
	Message string
	// Type is the OpenAI error type (`invalid_request_error`, ...), when the host gave one.
	Type string
	// Status is the HTTP status; for an error written inside a stream, the status its type stands for.
	Status int
	// OperationID is the operation called: ChatCompletions, Completions or ListModels.
	OperationID string
	// RequestID is the platform's id of the call (X-Sigvard-Request), for the endpoint's request journal.
	RequestID string
	// RetryAfter is how long the host asked to wait, when it said (a rate limit, a busy endpoint).
	RetryAfter time.Duration
	// MayHaveApplied says that a completion may have been served although no whole answer came.
	MayHaveApplied bool
	// Cause is the error underneath, if any.
	Cause error
}

// Error answers the code and the message; never the key.
func (e *Error) Error() string {
	var text strings.Builder
	text.WriteString("sigvard inference: ")
	if e.Code != "" {
		text.WriteString(e.Code)
		text.WriteString(": ")
	}
	text.WriteString(e.Message)
	return text.String()
}

// Unwrap answers the cause.
func (e *Error) Unwrap() error {
	return e.Cause
}

// Is reports a KindCanceled error as context.Canceled and a KindTimeout error as context.DeadlineExceeded.
func (e *Error) Is(target error) bool {
	return (e.Kind == KindCanceled && target == context.Canceled) ||
		(e.Kind == KindTimeout && target == context.DeadlineExceeded)
}
