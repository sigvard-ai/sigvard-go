package sigvard

// RequestArgs is what an untyped call (Client.Request) sends: the values of the route's path, query and header
// parameters by their names in the reference, and the body. A nil value is left out; a slice in Query repeats its
// name. Body is sent as JSON, or, for an operation that takes bytes, read from an io.Reader or a []byte.
type RequestArgs struct {
	Path   map[string]any
	Query  map[string]any
	Header map[string]string
	Body   any
}
