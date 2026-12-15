package sigvard

// TokensService holds personal access keys by API. Every method needs the owner-only tokens:write. A key's secret is
// answered once, when it is created.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type TokensService struct {
	client *Client
}

func newTokensService(c *Client) *TokensService {
	return &TokensService{client: c}
}
