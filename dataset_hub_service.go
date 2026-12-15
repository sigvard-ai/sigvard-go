package sigvard

// DatasetHubService holds a look at the Hub's datasets before an import: search, describe, preview.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type DatasetHubService struct {
	client *Client
}

func newDatasetHubService(c *Client) *DatasetHubService {
	return &DatasetHubService{client: c}
}
