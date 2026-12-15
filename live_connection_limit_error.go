package sigvard

// LiveConnectionLimitError says that the organization already holds all the live connections its keys may open (20
// across every hub): the hub closed this one at once and asked for no reconnect. Close another connection, then
// subscribe again.
type LiveConnectionLimitError struct{ *ErrorInfo }
