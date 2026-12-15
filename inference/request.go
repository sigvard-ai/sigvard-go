package inference

// request is one call to the inference host, as the transport sends it.
type request struct {
	method string
	// path is the route under the base URL, such as /chat/completions.
	path string
	// body is sent as JSON when not nil.
	body any
	// operationID is the operation's id in the reference, for errors.
	operationID string
}
