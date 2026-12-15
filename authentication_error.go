package sigvard

// AuthenticationError says that there is no valid access: the key was revoked, expired or narrowed, or the access
// token was refused (401).
type AuthenticationError struct{ *ErrorInfo }
