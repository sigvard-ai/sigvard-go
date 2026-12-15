package inference

// retryMode says when a call to an endpoint is tried again: retryRead (the model list) on a rate limit,
// a 5xx or a lost connection; retryRefusedOnly (a whole completion) only on a rate limit or a busy endpoint's 503 with
// Retry-After, which the host answers before the model reads anything; retryNever (a stream).
type retryMode int

const (
	retryNever retryMode = iota
	retryRead
	retryRefusedOnly
)
