package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	sigvard "github.com/sigvard-ai/sigvard-go"
)

// DefaultTolerance is how far the signed time may be from now when WithTolerance is not given: five minutes.
const DefaultTolerance = 300 * time.Second

// Verify checks a webhook post and answers its typed event. There is no way to read an event without
// this check.
//
// It reads Sigvard-Signature: t=<unix seconds>,v1=<hex>, or the older X-Sigvard-Signature: v1=<hex> with
// X-Sigvard-Timestamp; recomputes the HMAC-SHA256 of "<t>.<raw body>" keyed by the webhook's secret and compares it in
// constant time; refuses a signed time further than the tolerance from now (a replay); and reads the body as an
// Event. body is the raw body exactly as received: a body parsed to JSON and written again does not verify.
//
// It answers a *SignatureError on a missing or wrong signature, a time outside the tolerance, or a signed body that
// is not a JSON event, and a *sigvard.InvalidRequestError when no secret is given.
func Verify(body []byte, header http.Header, secret string, opts ...Option) (*Event, error) {
	config := verifyConfig{tolerance: DefaultTolerance, now: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(&config)
		}
	}
	secrets := append([]string{secret}, config.otherSecrets...)
	for _, given := range secrets {
		if strings.TrimSpace(given) == "" {
			return nil, &sigvard.InvalidRequestError{ErrorInfo: &sigvard.ErrorInfo{Message: "Give the webhook's secret to verify its posts."}}
		}
	}
	if config.tolerance < 0 {
		return nil, &sigvard.InvalidRequestError{ErrorInfo: &sigvard.ErrorInfo{Message: "The tolerance is a duration of 0 or more."}}
	}

	parts, err := readSignedParts(header)
	if err != nil {
		return nil, err
	}
	signed := make([]byte, 0, len(parts.timestamp)+1+len(body))
	signed = append(append(append(signed, parts.timestamp...), '.'), body...)

	matched := false
	for _, given := range secrets {
		mac := hmac.New(sha256.New, []byte(strings.TrimSpace(given)))
		mac.Write(signed)
		expected := mac.Sum(nil)
		for _, signature := range parts.signatures {
			// Every signature is compared, whatever an earlier one gave, so the time taken tells nothing.
			matched = sameSignature(expected, signature) || matched
		}
	}
	if !matched {
		return nil, signatureError(FailureMismatch, "The signature is not the body's under the webhook's secret.")
	}

	signedAt, err := strconv.ParseInt(parts.timestamp, 10, 64)
	tolerance := int64(config.tolerance / time.Second)
	if err != nil || abs(config.now().Unix()-signedAt) > tolerance {
		return nil, signatureError(FailureExpired, fmt.Sprintf("The post was signed at %s, more than %d s from now: refused as a replay.",
			parts.timestamp, tolerance))
	}

	var base struct {
		ID             string  `json:"id"`
		Type           *string `json:"type"`
		CreatedAt      string  `json:"createdAt"`
		OrganizationID string  `json:"organizationId"`
	}
	if json.Unmarshal(body, &base) != nil || base.Type == nil {
		return nil, signatureError(FailureBody, "The post is signed but its body is not a JSON event (is the webhook in the Slack format?).")
	}
	var event Event
	if json.Unmarshal(body, &event) != nil {
		// A part shaped otherwise than this SDK version knows: the event is answered as it came, its body in Raw.
		event = Event{ID: base.ID, Type: EventType(*base.Type), CreatedAt: base.CreatedAt, OrganizationID: base.OrganizationID}
	}
	event.Raw = append(json.RawMessage(nil), body...)
	return &event, nil
}

// sameSignature is true when hex (a signature as the header gives it) is expected, compared in constant time.
func sameSignature(expected []byte, signature string) bool {
	if len(signature) != hex.EncodedLen(len(expected)) {
		return false
	}
	given, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	return hmac.Equal(expected, given)
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
