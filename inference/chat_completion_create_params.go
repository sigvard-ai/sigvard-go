package inference

// ChatCompletionCreateParams is the body of POST /chat/completions. Model is the endpoint's slug or one of its saves'
// names (Models.List lists them). Fields left zero are not sent; Extra holds fields not named here, sent as given.
// Whether the answer streams is chosen by the method: Create or CreateStream.
type ChatCompletionCreateParams struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	// StreamOptions applies to CreateStream: IncludeUsage adds a last chunk with the usage.
	StreamOptions       *StreamOptions  `json:"stream_options,omitempty"`
	MaxTokens           *int            `json:"max_tokens,omitempty"`
	MaxCompletionTokens *int            `json:"max_completion_tokens,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
	TopP                *float64        `json:"top_p,omitempty"`
	N                   *int            `json:"n,omitempty"`
	Stop                []string        `json:"stop,omitempty"`
	PresencePenalty     *float64        `json:"presence_penalty,omitempty"`
	FrequencyPenalty    *float64        `json:"frequency_penalty,omitempty"`
	Seed                *int64          `json:"seed,omitempty"`
	Logprobs            *bool           `json:"logprobs,omitempty"`
	TopLogprobs         *int            `json:"top_logprobs,omitempty"`
	ResponseFormat      *ResponseFormat `json:"response_format,omitempty"`
	Tools               []Tool          `json:"tools,omitempty"`
	// ToolChoice is "none", "auto", "required" or {"type": "function", "function": {"name": ...}}.
	ToolChoice any    `json:"tool_choice,omitempty"`
	User       string `json:"user,omitempty"`
	// Extra holds fields not named here, sent as given.
	Extra map[string]any `json:"-"`
}
