package sigvard

import "context"

// The method of client.Search, the Go form of the TypeScript SDK's SearchResource.

// Query finds objects by the text q, narrowed by portal, scope or object type (params may be nil; its Q is set from
// q).
func (s *SearchService) Query(ctx context.Context, q string, params *SearchParams, opts ...RequestOption) (*SearchResults, error) {
	var p SearchParams
	if params != nil {
		p = *params
	}
	p.Q = &q
	return s.client.Raw.Search(ctx, p, opts...)
}
