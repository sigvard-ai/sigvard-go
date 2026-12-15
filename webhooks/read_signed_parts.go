package webhooks

import (
	"net/http"
	"strings"
)

// readHeader answers a header's value, its name matched in any case (a canonical http.Header and a map written by
// hand alike), repeated values joined by commas; ok is false when it is absent.
func readHeader(header http.Header, name string) (value string, ok bool) {
	if values, found := header[http.CanonicalHeaderKey(name)]; found {
		return strings.Join(values, ","), true
	}
	for key, values := range header {
		if strings.EqualFold(key, name) {
			return strings.Join(values, ","), true
		}
	}
	return "", false
}

// signaturesIn answers the v1 signatures among comma-separated parts.
func signaturesIn(parts []string) []string {
	var signatures []string
	for _, part := range parts {
		if signature, ok := strings.CutPrefix(part, "v1="); ok {
			signatures = append(signatures, signature)
		}
	}
	return signatures
}

// splitParts answers the trimmed, non-empty comma-separated parts of a header.
func splitParts(value string) []string {
	var parts []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

// allDigits is true for a non-empty run of ASCII digits.
func allDigits(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// readSignedParts answers the signed time and signatures of a post: from Sigvard-Signature: t=<unix seconds>,v1=<hex>,
// or, when it is absent, from the older X-Sigvard-Signature: v1=<hex> with X-Sigvard-Timestamp.
func readSignedParts(header http.Header) (signedParts, error) {
	if combined, ok := readHeader(header, HeaderSignature); ok && strings.TrimSpace(combined) != "" {
		parts := splitParts(combined)
		timestamp := ""
		for _, part := range parts {
			if value, found := strings.CutPrefix(part, "t="); found {
				timestamp = value
				break
			}
		}
		signatures := signaturesIn(parts)
		if !allDigits(timestamp) || len(signatures) == 0 {
			return signedParts{}, signatureError(FailureMalformed, "The "+HeaderSignature+" header is not t=<unix seconds>,v1=<hex>.")
		}
		return signedParts{timestamp: timestamp, signatures: signatures}, nil
	}

	legacy, _ := readHeader(header, HeaderLegacySignature)
	timestamp, _ := readHeader(header, HeaderLegacyTimestamp)
	legacy, timestamp = strings.TrimSpace(legacy), strings.TrimSpace(timestamp)
	if legacy == "" || timestamp == "" {
		return signedParts{}, signatureError(FailureMissing, "The post carries no "+HeaderSignature+" header (nor "+
			HeaderLegacySignature+" with "+HeaderLegacyTimestamp+").")
	}
	var parts []string
	for _, part := range strings.Split(legacy, ",") {
		parts = append(parts, strings.TrimSpace(part))
	}
	signatures := signaturesIn(parts)
	if !allDigits(timestamp) || len(signatures) == 0 {
		return signedParts{}, signatureError(FailureMalformed, "The "+HeaderLegacySignature+" or "+HeaderLegacyTimestamp+
			" header cannot be read.")
	}
	return signedParts{timestamp: timestamp, signatures: signatures}, nil
}
