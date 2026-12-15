package inference

import "encoding/json"

// ChatCompletionChoice is one choice of a chat answer: the message and why the model stopped (stop, length,
// tool_calls, content_filter).
type ChatCompletionChoice struct {
	Index        int             `json:"index"`
	Message      ChatMessage     `json:"message"`
	FinishReason string          `json:"finish_reason"`
	Logprobs     json.RawMessage `json:"logprobs,omitempty"`
}
