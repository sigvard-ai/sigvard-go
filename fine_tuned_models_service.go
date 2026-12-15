package sigvard

// FineTunedModelsService holds saves added to Models, with their lineage.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type FineTunedModelsService struct {
	client *Client
}

func newFineTunedModelsService(c *Client) *FineTunedModelsService {
	return &FineTunedModelsService{client: c}
}
