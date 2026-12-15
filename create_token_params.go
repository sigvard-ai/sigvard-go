package sigvard

// CreateTokenParams is what Tokens.Create makes a key with: its name, scopes and lifetime in days. Every key expires
// (at most 90 days); the API refuses a key that never expires, so the SDK does not offer one.
type CreateTokenParams struct {
	// Name is the key's name, 1 to 100 characters.
	Name string
	// OrganizationID is the organization the key acts in; the calling key's own when empty.
	OrganizationID string
	// Scopes are the scopes the key carries, such as runs:read.
	Scopes []string
	// LifetimeDays is how many days the key lives; the API's default when nil.
	LifetimeDays *int
}
