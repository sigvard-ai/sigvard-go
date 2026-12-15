package inference

// FunctionDefinition is a function the model may call: its name, what it does and its parameters as a JSON Schema.
type FunctionDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}
