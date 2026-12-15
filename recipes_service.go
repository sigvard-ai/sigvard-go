package sigvard

// RecipesService holds recipes: compositions of the steps for the common paths, every spending limit required and the
// machine chosen by the caller.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type RecipesService struct {
	client *Client
}

func newRecipesService(c *Client) *RecipesService {
	return &RecipesService{client: c}
}
