package inference

// ModelList is the answer of GET /models: the names the endpoint's key may call.
type ModelList struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}
