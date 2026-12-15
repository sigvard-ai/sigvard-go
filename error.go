package sigvard

// Error is any error the SDK answers. Read the details of one whatever its class with errors.As:
//
//	var failure sigvard.Error
//	if errors.As(err, &failure) {
//		log.Println(failure.Info().Code, failure.Info().RequestID)
//	}
//
// Match a class with errors.As on its pointer type (*RefusedError, *NotFoundError, ...).
type Error interface {
	error
	Info() *ErrorInfo
}
