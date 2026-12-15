package sigvard

import (
	"context"
	"errors"
)

// contextError answers the error of a context that ended: a TimeoutError at its deadline, a CanceledError otherwise.
func contextError(ctx context.Context, operationID, what string) error {
	cause := ctx.Err()
	if errors.Is(cause, context.DeadlineExceeded) {
		return &TimeoutError{&ErrorInfo{Message: what + " reached the context's deadline.", OperationID: operationID, Cause: cause}}
	}
	return &CanceledError{&ErrorInfo{Message: what + " was cancelled.", OperationID: operationID, Cause: cause}}
}
