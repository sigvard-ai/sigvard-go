package sigvard

import "time"

// accessToken is an access token and when it ends (zero when unknown).
type accessToken struct {
	token     string
	expiresAt time.Time
}

// withExpiry reads when a token ends from its claims.
func withExpiry(token string) accessToken {
	return accessToken{token: token, expiresAt: decodeClaims(token).ExpiresAt}
}
