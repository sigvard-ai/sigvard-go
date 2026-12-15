package sigvard

// readOrUnread answers the path segment that marks a notice read or unread.
func readOrUnread(read bool) string {
	if read {
		return "read"
	}
	return "unread"
}
