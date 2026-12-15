package inference

// ImageURL is the image of an image_url content part, for models that read images.
type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}
