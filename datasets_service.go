package sigvard

// DatasetsService holds datasets: upload, import, rows, analysis, quality, revisions, the Hub. Scopes datasets:read
// and datasets:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type DatasetsService struct {
	client *Client
	// Imports: A dataset's imports from the Hub, an address or a bucket: read, list, cancel and wait.
	Imports *DatasetImportsService
	// Revisions: A dataset's revisions: list, switch, duplicate, and a new corpus uploaded or imported as the next one.
	Revisions *DatasetRevisionsService
	// Hub: A look at the Hub's datasets before an import: search, describe, preview.
	Hub *DatasetHubService
}

func newDatasetsService(c *Client) *DatasetsService {
	return &DatasetsService{client: c, Imports: newDatasetImportsService(c), Revisions: newDatasetRevisionsService(c), Hub: newDatasetHubService(c)}
}
