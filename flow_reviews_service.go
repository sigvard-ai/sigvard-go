package sigvard

// FlowReviewsService holds the reviews a flow's stages wait for; a person gives them, a program reads them.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type FlowReviewsService struct {
	client *Client
}

func newFlowReviewsService(c *Client) *FlowReviewsService {
	return &FlowReviewsService{client: c}
}
