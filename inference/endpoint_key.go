package inference

import "log/slog"

// endpointKey holds the endpoint's key so that it never prints: every way of formatting, logging or encoding it
// answers a placeholder. Only the transport reads it as a string, for the bearer.
type endpointKey string

const redacted = "[endpoint key]"

// String hides the key.
func (k endpointKey) String() string { return redacted }

// GoString hides the key.
func (k endpointKey) GoString() string { return redacted }

// MarshalJSON hides the key.
func (k endpointKey) MarshalJSON() ([]byte, error) { return []byte(`"` + redacted + `"`), nil }

// LogValue hides the key.
func (k endpointKey) LogValue() slog.Value { return slog.StringValue(redacted) }
