package sigvard

// ServerError says that a passing failure of the platform (5xx) was not got past by the retries.
type ServerError struct{ *ErrorInfo }
