package sigvard

import "context"

// TimeoutError says that no answer came within the time allowed (the attempt's timeout or the context's deadline), or
// that a wait reached its deadline. errors.Is(err, context.DeadlineExceeded) holds for it.
type TimeoutError struct{ *ErrorInfo }

// Is reports a TimeoutError as context.DeadlineExceeded.
func (e *TimeoutError) Is(target error) bool {
	return target == context.DeadlineExceeded
}
