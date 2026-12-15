package sigvard

// UnexpectedStatusError says that a wait ended because the object reached another end than the one waited for (a
// failed run, a failed import).
type UnexpectedStatusError struct {
	*ErrorInfo
	// Object is the object as it ended, of the type the wait reads (such as *RunView).
	Object any
	// ObjectStatus is its status, as the API names it.
	ObjectStatus string
}
