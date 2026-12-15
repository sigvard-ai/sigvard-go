package inference

// ErrorKind names the class of an Error: the same classes as the Sigvard SDK's error types.
type ErrorKind string

// The kinds of Error.
const (
	// KindRefused is a refusal of another kind.
	KindRefused ErrorKind = "refused"
	// KindAuthentication: the key is missing, wrong, revoked or ended (401).
	KindAuthentication ErrorKind = "authentication"
	// KindPermissionDenied: the key does not allow the call (403).
	KindPermissionDenied ErrorKind = "permission_denied"
	// KindNotFound: no such model on the endpoint (404).
	KindNotFound ErrorKind = "not_found"
	// KindInvalidRequest: the call is wrong as given (400, 413, 422, or refused before it was sent).
	KindInvalidRequest ErrorKind = "invalid_request"
	// KindRateLimit: a rate limit was met (429) and the retries were used up.
	KindRateLimit ErrorKind = "rate_limit"
	// KindServer: the endpoint or the host failed (5xx), or wrote something that is not its protocol.
	KindServer ErrorKind = "server"
	// KindConnection: no answer came, or a stream broke before it ended.
	KindConnection ErrorKind = "connection"
	// KindTimeout: no answer within the time allowed, or the context's deadline.
	KindTimeout ErrorKind = "timeout"
	// KindCanceled: the caller's context was cancelled.
	KindCanceled ErrorKind = "canceled"
)
