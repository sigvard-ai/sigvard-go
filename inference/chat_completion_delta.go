package inference

// ChatCompletionDelta is the next piece of a choice's message in a streamed chunk.
type ChatCompletionDelta struct {
	Role      string          `json:"role,omitempty"`
	Content   string          `json:"content"`
	ToolCalls []ToolCallDelta `json:"tool_calls,omitempty"`
}
