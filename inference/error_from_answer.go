package inference

import (
	"encoding/json"
	"strconv"
	"time"
)

// statusOfType is the status an OpenAI error type stands for, for an error written inside a stream (no status there).
var statusOfType = map[string]int{
	"authentication_error":  401,
	"permission_error":      403,
	"invalid_request_error": 400,
	"rate_limit_error":      429,
}

// errorFromAnswer reads a refusal of the inference host from the OpenAI shape `{"error": {message, type, code}}`
// into an *Error. status is 0 for an error written inside a stream: its type stands for it then.
func errorFromAnswer(status int, body []byte, retryAfter time.Duration, requestID, operationID string) *Error {
	var shape struct {
		Error json.RawMessage `json:"error"`
	}
	_ = json.Unmarshal(body, &shape)
	var detail struct {
		Message any `json:"message"`
		Type    any `json:"type"`
		Code    any `json:"code"`
	}
	var plain string
	if err := json.Unmarshal(shape.Error, &detail); err != nil {
		_ = json.Unmarshal(shape.Error, &plain)
	}
	typ, _ := detail.Type.(string)
	code := typ
	switch value := detail.Code.(type) {
	case string:
		code = value
	case float64:
		code = strconv.FormatFloat(value, 'f', -1, 64)
	}
	if status == 0 {
		status = statusOfType[typ]
	}
	if status == 0 {
		status = 500
	}
	message, _ := detail.Message.(string)
	if message == "" {
		message = plain
	}
	if message == "" {
		message = "The endpoint answered " + strconv.Itoa(status) + "."
	}
	failure := &Error{Kind: kindOfStatus(status), Code: code, Message: message, Type: typ, Status: status,
		OperationID: operationID, RequestID: requestID}
	if failure.Kind == KindRateLimit {
		failure.RetryAfter = retryAfter
	}
	return failure
}

// kindOfStatus is the class of a refusal with the given status.
func kindOfStatus(status int) ErrorKind {
	switch {
	case status == 401:
		return KindAuthentication
	case status == 403:
		return KindPermissionDenied
	case status == 404:
		return KindNotFound
	case status == 429:
		return KindRateLimit
	case status == 400 || status == 413 || status == 422:
		return KindInvalidRequest
	case status >= 500:
		return KindServer
	default:
		return KindRefused
	}
}
