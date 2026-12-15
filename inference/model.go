package inference

// Model is a model an endpoint serves: its own, or one of its saves, named as ChatCompletionCreateParams.Model takes
// it.
type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}
