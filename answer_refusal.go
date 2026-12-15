package sigvard

import "time"

// answerRefusal is a refusal as the platform answers it: the envelope's fields, when the body had them.
type answerRefusal struct {
	status      int
	resultCode  *int
	message     string
	retryAfter  time.Duration
	operationID string
	requestID   string
}
