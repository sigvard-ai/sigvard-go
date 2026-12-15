package inference

// FunctionCall is the function an assistant called and the arguments it wrote, as JSON text.
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
