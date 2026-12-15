package inference

// chatCompletionBody is what Create and CreateStream send: the params, with stream set by the method.
type chatCompletionBody struct {
	params ChatCompletionCreateParams
	stream bool
}

// MarshalJSON writes the params and their extra fields, with "stream": true for a stream.
func (b chatCompletionBody) MarshalJSON() ([]byte, error) {
	type named ChatCompletionCreateParams
	params := b.params
	if !b.stream {
		params.StreamOptions = nil
	}
	return withExtra(struct {
		named
		Stream bool `json:"stream,omitempty"`
	}{named(params), b.stream}, params.Extra, "stream", "stream_options")
}
