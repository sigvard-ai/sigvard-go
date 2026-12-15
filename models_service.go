package sigvard

// ModelsService holds models: the organization's models, the Hub search, imports, fine-tuned models. Scopes
// models:read and models:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type ModelsService struct {
	client *Client
	// FineTuned: Saves added to Models, with their lineage.
	FineTuned *FineTunedModelsService
}

func newModelsService(c *Client) *ModelsService {
	return &ModelsService{client: c, FineTuned: newFineTunedModelsService(c)}
}
