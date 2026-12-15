package sigvard

import (
	"fmt"
	"regexp"
	"strings"
)

var codePattern = regexp.MustCompile(`^([A-Z][A-Z0-9_]{2,})(?::\s*([\s\S]*))?$`)

// splitCode splits the platform's `CODE: sentence` (or `RATE_LIMITED:key`) into its code and the rest.
func splitCode(message string) (code, rest string) {
	text := strings.TrimSpace(message)
	match := codePattern.FindStringSubmatch(text)
	if match == nil {
		return "", text
	}
	return match[1], strings.TrimSpace(match[2])
}

// errorFromAnswer answers the typed error of a refused or failed answer.
func errorFromAnswer(answer answerRefusal) error {
	code, rest := splitCode(answer.message)
	text := rest
	if text == "" {
		text = strings.TrimSpace(answer.message)
	}
	if text == "" {
		text = fmt.Sprintf("The API answered %d.", answer.status)
	}
	info := &ErrorInfo{
		Code:        code,
		Message:     text,
		Status:      answer.status,
		ResultCode:  answer.resultCode,
		OperationID: answer.operationID,
		RequestID:   answer.requestID,
	}
	switch {
	case answer.status == 401:
		return &AuthenticationError{info}
	case answer.status == 403 || code == "PERMISSION_DENIED":
		permission := ""
		if words := strings.Fields(rest); len(words) > 0 {
			permission = words[0]
		}
		return &PermissionDeniedError{ErrorInfo: info, Permission: permission}
	case answer.status == 404:
		return &NotFoundError{info}
	case answer.status == 429 || code == "RATE_LIMITED":
		limit := ""
		if code == "RATE_LIMITED" {
			limit = rest
		}
		return &RateLimitError{ErrorInfo: info, RetryAfter: answer.retryAfter, Limit: limit}
	case answer.status >= 500:
		return &ServerError{info}
	case answer.status == 400 && answer.resultCode == nil:
		return &InvalidRequestError{info}
	default:
		return &RefusedError{info}
	}
}
