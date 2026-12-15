package sigvard

// fileAnswer answers a call's options with the answer read as a file, leaving the caller's slice as it was.
func fileAnswer(opts []RequestOption) []RequestOption {
	return append(append(make([]RequestOption, 0, len(opts)+1), opts...), WithFileAnswer())
}
