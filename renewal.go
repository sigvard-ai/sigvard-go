package sigvard

// renewal is one renewal in flight, shared by every call that waits for it.
type renewal struct {
	done  chan struct{}
	token accessToken
	err   error
}
