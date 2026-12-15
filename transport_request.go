package sigvard

// transportRequest is one call as the transport sends it.
type transportRequest struct {
	method string
	// path is the route as the reference names it, starting with /api/.
	path   string
	query  map[string]any
	header map[string]string
	body   any
	// bodyKind says how body travels.
	bodyKind BodyKind
	// answer says how the answer is read.
	answer      AnswerKind
	auth        authMode
	bearer      string
	retry       retryMode
	operationID string
}
