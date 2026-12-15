package sigvard

// PlannerService holds planning: starter settings, the settings resolved, the card memory, requirements, the machines
// on offer and what a run costs on one. Nothing here rents or spends; the caller picks the offer a launch rents.
// Scopes runs:read and runs:draft.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type PlannerService struct {
	client *Client
	// Requirements: Requirements of a dataset and a model: ask for them, read them, wait until they are ready.
	Requirements *PlannerRequirementsService
	// History: What earlier runs of the organization teach a plan: outcomes per goal, runs per goal, gradients, profile
	// gains.
	History *PlannerHistoryService
}

func newPlannerService(c *Client) *PlannerService {
	return &PlannerService{client: c, Requirements: newPlannerRequirementsService(c), History: newPlannerHistoryService(c)}
}
