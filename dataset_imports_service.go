package sigvard

// DatasetImportsService holds a dataset's imports from the Hub, an address or a bucket: read, list, cancel and wait.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type DatasetImportsService struct {
	client *Client
}

func newDatasetImportsService(c *Client) *DatasetImportsService {
	return &DatasetImportsService{client: c}
}
