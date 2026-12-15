package sigvard

// ConnectionError says that no answer came: the connection failed or was lost.
type ConnectionError struct{ *ErrorInfo }
