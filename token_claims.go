package sigvard

import "time"

// TokenClaims is what the client reads from an access token (decoded, never verified: the platform verifies it).
type TokenClaims struct {
	// OrganizationID is the organization the key belongs to.
	OrganizationID string
	// Permissions are the permissions the access token carries.
	Permissions []string
	// ExpiresAt is when the access token ends; zero when unknown.
	ExpiresAt time.Time
}
