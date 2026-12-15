package sigvard

import "github.com/sigvard-ai/sigvard-go/inference"

// inferenceError is the error mapper InferenceService.Client gives the inference client: it answers the error class
// of this package that the failure's Kind names, with the *inference.Error as its cause (errors.As finds either).
// Package inference cannot import this one (this one imports it), so the classes come to it through the mapper.
func inferenceError(failure *inference.Error) error {
	info := &ErrorInfo{Code: failure.Code, Message: failure.Message, Status: failure.Status, OperationID: failure.OperationID,
		RequestID: failure.RequestID, MayHaveApplied: failure.MayHaveApplied, Cause: failure}
	switch failure.Kind {
	case inference.KindAuthentication:
		return &AuthenticationError{info}
	case inference.KindPermissionDenied:
		return &PermissionDeniedError{ErrorInfo: info}
	case inference.KindNotFound:
		return &NotFoundError{info}
	case inference.KindInvalidRequest:
		return &InvalidRequestError{info}
	case inference.KindRateLimit:
		return &RateLimitError{ErrorInfo: info, RetryAfter: failure.RetryAfter}
	case inference.KindServer:
		return &ServerError{info}
	case inference.KindConnection:
		return &ConnectionError{info}
	case inference.KindTimeout:
		return &TimeoutError{info}
	case inference.KindCanceled:
		return &CanceledError{info}
	}
	return &RefusedError{info}
}
