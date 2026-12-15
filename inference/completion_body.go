package inference

// completionBody is what Create and CreateStream send: the params, with stream set by the method.
type completionBody struct {
	params CompletionCreateParams
	stream bool
}

// MarshalJSON writes the params, the prompt (a list when Prompts is set) and their extra fields, with "stream": true
// for a stream.
func (b completionBody) MarshalJSON() ([]byte, error) {
	type named CompletionCreateParams
	params := b.params
	if !b.stream {
		params.StreamOptions = nil
	}
	var prompt any = params.Prompt
	if params.Prompts != nil {
		prompt = params.Prompts
	}
	return withExtra(struct {
		named
		Prompt any  `json:"prompt"`
		Stream bool `json:"stream,omitempty"`
	}{named(params), prompt, b.stream}, params.Extra, "stream", "stream_options")
}
