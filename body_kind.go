package sigvard

// BodyKind is how an operation's request body travels.
type BodyKind string

const (
	// BodyNone is an operation without a body.
	BodyNone BodyKind = ""
	// BodyJSON is a JSON body.
	BodyJSON BodyKind = "json"
	// BodyBinary is a body of bytes sent as application/octet-stream.
	BodyBinary BodyKind = "binary"
)
