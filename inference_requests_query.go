package sigvard

// InferenceRequestsQuery is what Inference.Requests takes.
type InferenceRequestsQuery struct {
	// Take is how many of the latest calls to answer; the platform's default when 0.
	Take int
}
