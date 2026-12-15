package inference

// OpenAIOptions is what another OpenAI client needs to call the endpoint: its base URL and API key. It holds the
// endpoint's key: keep it out of logs and out of browsers. Printing it hides the key.
type OpenAIOptions struct {
	// BaseURL is the inference host, such as https://inference.sigvard.ai/api/v1.
	BaseURL string
	// APIKey is the endpoint's key.
	APIKey string
}

// String hides the key.
func (o OpenAIOptions) String() string {
	return "{BaseURL:" + o.BaseURL + " APIKey:" + redacted + "}"
}

// GoString hides the key.
func (o OpenAIOptions) GoString() string {
	return "inference.OpenAIOptions{BaseURL:" + `"` + o.BaseURL + `"` + ", APIKey:" + `"` + redacted + `"}`
}
