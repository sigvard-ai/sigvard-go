package sigvard

import "strings"

// ErrorInfo is what every error of the SDK carries. Each class of error (RefusedError, NotFoundError, ...) embeds it,
// so its fields read directly on the class: `refused.Code`.
type ErrorInfo struct {
	// Code is the platform's stable code, such as RUN_PLAN_OVER_BALANCE, when it gave one.
	Code string
	// Message is the sentence the portal shows, or what the SDK says went wrong.
	Message string
	// Status is the HTTP status, when an answer came.
	Status int
	// ResultCode is the envelope's resultCode, when the answer had one.
	ResultCode *int
	// OperationID is the operation that was called.
	OperationID string
	// RequestID is the request's id, when the API answered one.
	RequestID string
	// MayHaveApplied says that a write may have been applied although no answer said so (a lost connection, a
	// timeout): read the object before trying again.
	MayHaveApplied bool
	// Cause is the error underneath, if any.
	Cause error
}

// Error answers the code and the message; never a key or a token.
func (e *ErrorInfo) Error() string {
	var text strings.Builder
	text.WriteString("sigvard: ")
	if e.Code != "" {
		text.WriteString(e.Code)
		text.WriteString(": ")
	}
	text.WriteString(e.Message)
	return text.String()
}

// Unwrap answers the cause.
func (e *ErrorInfo) Unwrap() error {
	return e.Cause
}

// Info answers the details, whatever the class of the error.
func (e *ErrorInfo) Info() *ErrorInfo {
	return e
}
