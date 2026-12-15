package sigvard

import "context"

// CanceledError says that the caller's context was cancelled: the call, its retries or a wait stopped. Waiting stops,
// never the object waited for. errors.Is(err, context.Canceled) holds for it.
type CanceledError struct{ *ErrorInfo }

// Is reports a CanceledError as context.Canceled.
func (e *CanceledError) Is(target error) bool {
	return target == context.Canceled
}
