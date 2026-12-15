package inference

// CompletionCreateParams is the body of POST /completions: plain text in, text out. Prompt is the text to continue;
// Prompts, when set, is sent in its place as a list. Fields left zero are not sent; Extra holds fields not named
// here, sent as given. Whether the answer streams is chosen by the method: Create or CreateStream.
type CompletionCreateParams struct {
	Model   string   `json:"model"`
	Prompt  string   `json:"-"`
	Prompts []string `json:"-"`
	// StreamOptions applies to CreateStream: IncludeUsage adds a last chunk with the usage.
	StreamOptions    *StreamOptions `json:"stream_options,omitempty"`
	MaxTokens        *int           `json:"max_tokens,omitempty"`
	Temperature      *float64       `json:"temperature,omitempty"`
	TopP             *float64       `json:"top_p,omitempty"`
	N                *int           `json:"n,omitempty"`
	Stop             []string       `json:"stop,omitempty"`
	PresencePenalty  *float64       `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64       `json:"frequency_penalty,omitempty"`
	Seed             *int64         `json:"seed,omitempty"`
	Logprobs         *int           `json:"logprobs,omitempty"`
	Echo             *bool          `json:"echo,omitempty"`
	Suffix           *string        `json:"suffix,omitempty"`
	User             string         `json:"user,omitempty"`
	// Extra holds fields not named here, sent as given.
	Extra map[string]any `json:"-"`
}
