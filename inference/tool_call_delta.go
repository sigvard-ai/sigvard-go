package inference

// ToolCallDelta is the next piece of a tool call in a streamed chunk: its id, type and name come in its first piece,
// its arguments in pieces to be joined.
type ToolCallDelta struct {
	Index    int          `json:"index"`
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type,omitempty"`
	Function FunctionCall `json:"function"`
}
