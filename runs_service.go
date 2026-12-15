package sigvard

// RunsService holds runs: the draft, the launch and its control, the run's metrics, console, cost and findings, and
// waits. Scopes runs:read, runs:draft, runs:launch and runs:stop. Calls that rent a machine spend money and take both
// spending limits as required fields; cancelling a wait or a stream never stops a run: it trains, and costs, until it
// is cancelled.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type RunsService struct {
	client *Client
	// Draft: The person's one run draft, shared with the Tuning wizard and every program holding that person's key: read
	// before it is written.
	Draft *RunDraftService
	// Configurations: Run settings saved under a name, to start a draft from.
	Configurations *RunConfigurationsService
	// Trials: Trial runs: a short paid start on a card before the whole run.
	Trials *RunTrialsService
	// Exports: A run's data out of the platform: the manifest, the metrics file and the experiment trackers. Scope
	// exports:write.
	Exports *RunExportsService
}

func newRunsService(c *Client) *RunsService {
	return &RunsService{client: c, Draft: newRunDraftService(c), Configurations: newRunConfigurationsService(c), Trials: newRunTrialsService(c), Exports: newRunExportsService(c)}
}
