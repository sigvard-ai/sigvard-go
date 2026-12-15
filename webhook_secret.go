package sigvard

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
)

// The shortest and longest webhook secret the platform keeps.
const (
	shortestWebhookSecret = 32
	longestWebhookSecret  = 512
)

// webhookSecret answers the secret to send: the caller's, checked as the platform checks it (32 to 512 printable
// characters without spaces, trimmed), or, when none is given, 32 random bytes from crypto/rand written as 64 hex
// characters.
func webhookSecret(operationID, given string) (string, error) {
	if given == "" {
		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			return "", err
		}
		return hex.EncodeToString(b[:]), nil
	}
	secret := strings.TrimSpace(given)
	if len(secret) < shortestWebhookSecret {
		return "", invalidFor(operationID, fmt.Sprintf("A webhook's secret is at least %d characters.", shortestWebhookSecret))
	}
	if len(secret) > longestWebhookSecret {
		return "", invalidFor(operationID, fmt.Sprintf("A webhook's secret is at most %d characters.", longestWebhookSecret))
	}
	for _, r := range secret {
		if r < '!' || r > '~' {
			return "", invalidFor(operationID, "A webhook's secret holds printable characters only, without spaces.")
		}
	}
	return secret, nil
}
