package inference

// StreamOptions are a stream's options: IncludeUsage adds a last chunk with the usage.
type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}
