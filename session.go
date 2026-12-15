package sigvard

import (
	"context"
	"sync"
	"time"
)

// renewBefore is how long before its end an access token is renewed.
const renewBefore = 5 * time.Minute

// session holds the access token: it gets one when needed, renews it before it ends, and shares one renewal among
// concurrent calls (single-flight).
type session struct {
	mu       sync.Mutex
	current  *accessToken
	pending  *renewal
	exchange func(ctx context.Context) (accessToken, error)
	source   TokenSource
	now      func() time.Time
}

func newSession(given string, exchange func(ctx context.Context) (accessToken, error), source TokenSource) *session {
	s := &session{exchange: exchange, source: source, now: time.Now}
	if given != "" {
		token := withExpiry(given)
		s.current = &token
	}
	return s
}

// token answers a valid access token, renewed first when it ends within five minutes.
func (s *session) token(ctx context.Context) (string, error) {
	s.mu.Lock()
	held := s.current
	if held != nil && !s.endsSoon(*held) {
		s.mu.Unlock()
		return held.token, nil
	}
	if s.exchange == nil && s.source == nil {
		s.mu.Unlock()
		if held != nil {
			return held.token, nil
		}
		return "", &AuthenticationError{&ErrorInfo{Message: "No API key, access token or token source was given."}}
	}
	flight := s.pending
	if flight == nil {
		flight = &renewal{done: make(chan struct{})}
		s.pending = flight
		// The renewal is shared: one caller's cancellation does not end it for the others. Each attempt keeps its own
		// timeout.
		go s.renew(context.WithoutCancel(ctx), flight)
	}
	s.mu.Unlock()
	select {
	case <-flight.done:
		return flight.token.token, flight.err
	case <-ctx.Done():
		return "", contextError(ctx, "", "Getting an access token")
	}
}

func (s *session) renew(ctx context.Context, flight *renewal) {
	var next accessToken
	var err error
	if s.exchange != nil {
		next, err = s.exchange(ctx)
	} else {
		var token string
		token, err = s.source(ctx)
		if err == nil {
			next = withExpiry(token)
		}
	}
	s.mu.Lock()
	if err == nil {
		s.current = &next
	}
	s.pending = nil
	s.mu.Unlock()
	flight.token, flight.err = next, err
	close(flight.done)
}

// invalidate forgets a token the platform refused, so the next call renews it; answers whether a renewal is possible.
func (s *session) invalidate(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current != nil && s.current.token == token {
		s.current = nil
	}
	return s.exchange != nil || s.source != nil
}

// claims answers the claims of the token held, if any.
func (s *session) claims() (TokenClaims, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil {
		return TokenClaims{}, false
	}
	return decodeClaims(s.current.token), true
}

func (s *session) endsSoon(token accessToken) bool {
	return !token.expiresAt.IsZero() && token.expiresAt.Sub(s.now()) <= renewBefore
}
