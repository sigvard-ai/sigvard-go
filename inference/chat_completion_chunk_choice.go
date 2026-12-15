package inference

import "encoding/json"

// ChatCompletionChunkChoice is one choice of a streamed chunk: the next piece of its message, and on its last chunk
// why the model stopped.
type ChatCompletionChunkChoice struct {
	Index        int                 `json:"index"`
	Delta        ChatCompletionDelta `json:"delta"`
	FinishReason string              `json:"finish_reason"`
	Logprobs     json.RawMessage     `json:"logprobs,omitempty"`
}
