package sigvard

// InvalidRequestError says that a value could not be read (400), or that the call cannot be made as asked.
type InvalidRequestError struct{ *ErrorInfo }
