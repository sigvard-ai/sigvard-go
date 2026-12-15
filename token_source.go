package sigvard

import "context"

// TokenSource answers a fresh access token. The client calls it at the start, whenever the token it holds nears its
// end, and after the platform refused it: the way a program gets tokens from its own server instead of holding a key.
type TokenSource func(ctx context.Context) (string, error)
