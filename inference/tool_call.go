package inference

// ToolCall is an assistant's call of one of the tools it was given.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}
