package webhooks

// SignatureFailure says why a webhook post was refused.
type SignatureFailure string

// The reasons a post is refused.
const (
	// FailureMissing: no signature or time header.
	FailureMissing SignatureFailure = "missing"
	// FailureMalformed: a header that cannot be read.
	FailureMalformed SignatureFailure = "malformed"
	// FailureMismatch: the signature is not the body's under the secret.
	FailureMismatch SignatureFailure = "mismatch"
	// FailureExpired: the signed time is outside the tolerance.
	FailureExpired SignatureFailure = "expired"
	// FailureBody: signed, but not a JSON event (a Slack-format webhook, for instance).
	FailureBody SignatureFailure = "body"
)
