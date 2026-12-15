package sigvard

// EvaluationService holds evaluation: a run's answers and their ratings, comparisons of runs and saves, scorings,
// suites and the proof report. Scopes runs:read, runs:draft, runs:launch (scorings) and exports:write.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type EvaluationService struct {
	client *Client
	// Blind: A run's blind review: pairs of answers rated without knowing which save wrote which.
	Blind *EvaluationBlindService
	// Comparisons: Saved comparisons of saves: kept, analysed, followed by their notifications.
	Comparisons *EvaluationComparisonsService
	// Scorings: Scorings of saves against a suite: quote, start, follow, wait.
	Scorings *EvaluationScoringsService
	// Suites: The organization's evaluation suites, which flows' evaluation stages and scorings run.
	Suites *EvaluationSuitesService
}

func newEvaluationService(c *Client) *EvaluationService {
	return &EvaluationService{client: c, Blind: newEvaluationBlindService(c), Comparisons: newEvaluationComparisonsService(c), Scorings: newEvaluationScoringsService(c), Suites: newEvaluationSuitesService(c)}
}
