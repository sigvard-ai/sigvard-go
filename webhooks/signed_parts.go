package webhooks

// signedParts is the signed time and the signatures a post's headers give.
type signedParts struct {
	// timestamp is the signed time, in Unix seconds, as the header wrote it.
	timestamp string
	// signatures are the v1 signatures, in hex.
	signatures []string
}
