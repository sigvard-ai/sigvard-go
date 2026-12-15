package sigvard

import (
	"encoding/json"
	"strings"
)

// envelope is the platform's answer envelope {isSuccess, resultCode, message, data}.
type envelope struct {
	IsSuccess  bool
	ResultCode *int
	Message    *string
	Data       json.RawMessage
}

// message answers the envelope's message, empty when null.
func (e envelope) message() string {
	if e.Message == nil {
		return ""
	}
	return *e.Message
}

// readEnvelope reads a body as the envelope when it is one: an object with a boolean isSuccess and a resultCode.
func readEnvelope(text []byte) (envelope, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(text, &fields) != nil {
		return envelope{}, false
	}
	var result envelope
	rawCode, hasCode := fields["resultCode"]
	if !hasCode {
		return envelope{}, false
	}
	switch strings.TrimSpace(string(fields["isSuccess"])) {
	case "true":
		result.IsSuccess = true
	case "false":
		result.IsSuccess = false
	default:
		return envelope{}, false
	}
	var code float64
	if json.Unmarshal(rawCode, &code) == nil {
		value := int(code)
		result.ResultCode = &value
	}
	if raw, ok := fields["message"]; ok {
		var text string
		if json.Unmarshal(raw, &text) == nil {
			result.Message = &text
		}
	}
	result.Data = fields["data"]
	return result, true
}
