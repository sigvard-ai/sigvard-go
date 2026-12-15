package inference

import "encoding/json"

// CompletionChoice is one choice of a completion: its text (in a stream, the next piece of it) and why the model
// stopped.
type CompletionChoice struct {
	Index        int             `json:"index"`
	Text         string          `json:"text"`
	FinishReason string          `json:"finish_reason"`
	Logprobs     json.RawMessage `json:"logprobs,omitempty"`
}
