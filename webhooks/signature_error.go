package webhooks

import (
	"strings"

	sigvard "github.com/sigvard-ai/sigvard-go"
)

// SignatureError says that a webhook post's signature or time does not check: answer it with a 4xx
// and do not act on it. Its Code is WEBHOOK_SIGNATURE_<REASON>, such as WEBHOOK_SIGNATURE_MISMATCH.
type SignatureError struct {
	*sigvard.ErrorInfo
	// Reason is why it was refused.
	Reason SignatureFailure
}

func signatureError(reason SignatureFailure, message string) *SignatureError {
	return &SignatureError{ErrorInfo: &sigvard.ErrorInfo{Code: "WEBHOOK_SIGNATURE_" + strings.ToUpper(string(reason)),
		Message: message}, Reason: reason}
}
