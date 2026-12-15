package sigvard

// answerAsFile answers a call's options with the answer read as a file (an io.ReadCloser), leaving the caller's slice
// as it was.
func answerAsFile(opts []RequestOption) []RequestOption {
	return append(append(make([]RequestOption, 0, len(opts)+1), opts...), WithFileAnswer())
}
