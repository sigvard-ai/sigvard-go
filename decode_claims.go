package sigvard

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// decodeClaims reads the organization, permissions and expiry of an access token; empty claims for anything
// unreadable.
func decodeClaims(token string) TokenClaims {
	claims := TokenClaims{Permissions: []string{}}
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return claims
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return claims
	}
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return claims
	}
	if org, ok := payload["orgId"].(string); ok {
		claims.OrganizationID = org
	}
	switch perm := payload["perm"].(type) {
	case []any:
		for _, item := range perm {
			if text, ok := item.(string); ok {
				claims.Permissions = append(claims.Permissions, text)
			}
		}
	case string:
		claims.Permissions = append(claims.Permissions, strings.FieldsFunc(perm, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
		})...)
	}
	if exp, ok := payload["exp"].(float64); ok {
		claims.ExpiresAt = time.UnixMilli(int64(exp * 1000))
	}
	return claims
}
