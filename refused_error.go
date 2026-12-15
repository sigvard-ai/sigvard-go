package sigvard

// RefusedError says that the request was read and refused (isSuccess false): Code says why, Message is the sentence
// the portal shows.
type RefusedError struct{ *ErrorInfo }
