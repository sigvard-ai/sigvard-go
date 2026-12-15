package inference

// ContentPart is one part of a message's content, for models that read parts: {Type: "text", Text: ...} or
// {Type: "image_url", ImageURL: ...}.
type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}
