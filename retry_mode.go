package sigvard

// retryMode says when a failed attempt may be repeated: retryRead on a rate limit, a 5xx or a lost connection;
// retryIdempotent the same, because its idempotency key makes a repeat harmless; retryOnce only on a rate limit, which
// did nothing.
type retryMode int

const (
	retryOnce retryMode = iota
	retryRead
	retryIdempotent
)
