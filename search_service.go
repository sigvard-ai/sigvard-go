package sigvard

// SearchService holds search across the organization's objects.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type SearchService struct {
	client *Client
}

func newSearchService(c *Client) *SearchService {
	return &SearchService{client: c}
}
