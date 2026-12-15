package inference

// Tool is a tool the model may call; Type is "function".
type Tool struct {
	Type     string             `json:"type"`
	Function FunctionDefinition `json:"function"`
}
