package sigvard

// DatasetRevisionsService holds a dataset's revisions: list, switch, duplicate, and a new corpus uploaded or imported
// as the next one.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type DatasetRevisionsService struct {
	client *Client
}

func newDatasetRevisionsService(c *Client) *DatasetRevisionsService {
	return &DatasetRevisionsService{client: c}
}
