package inference

import "encoding/json"

// ResponseFormat asks for the answer's form: Type "text", "json_object" or "json_schema" (with JSONSchema).
type ResponseFormat struct {
	Type       string          `json:"type"`
	JSONSchema json.RawMessage `json:"json_schema,omitempty"`
}
