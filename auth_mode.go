package sigvard

// authMode is what a call carries: the session's access token, a given bearer (the key, to the exchange), or nothing.
type authMode int

const (
	authAccessToken authMode = iota
	authBearer
	authNone
)
