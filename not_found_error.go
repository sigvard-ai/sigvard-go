package sigvard

// NotFoundError says that there is no such object in the key's organization (404).
type NotFoundError struct{ *ErrorInfo }
