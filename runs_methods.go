package sigvard

import "context"

// The methods of client.Runs that read and control runs, the Go form of the TypeScript SDK's
// RunsResource; Launch and Relaunch, the waits and the streams are in files of their own beside this one. Scopes
// runs:read, runs:draft, runs:launch and runs:stop. A run that is paused holds its machine, which stays rented and
// billed; only Cancel stops paying.

// List answers every run of the organization, whole.
func (s *RunsService) List(ctx context.Context, opts ...RequestOption) ([]RunView, error) {
	return s.client.Raw.ListRuns(ctx, opts...)
}

// Page answers the run catalogue as a pager, with its tab, search, sort and filters from params (nil: the
// first page of the default tab; params.Offset is where the reading starts, params.Limit the runs per page):
//
//	for row, err := range client.Runs.Page(&sigvard.ListRunCatalogPageParams{Tab: sigvard.Ptr("all")}).All(ctx) { ... }
func (s *RunsService) Page(params *ListRunCatalogPageParams, opts ...RequestOption) *Pager[RunCatalogItemView, int] {
	var p ListRunCatalogPageParams
	if params != nil {
		p = *params
	}
	return NewPager(func(ctx context.Context, offset *int) (Page[RunCatalogItemView, int], error) {
		page := p
		page.Offset = offset
		answer, err := s.client.Raw.ListRunCatalogPage(ctx, page, opts...)
		if err != nil || answer == nil {
			return Page[RunCatalogItemView, int]{}, err
		}
		result := Page[RunCatalogItemView, int]{Items: answer.Items}
		if answer.Next != nil && *answer.Next > 0 {
			result.Next = answer.Next
		}
		return result, nil
	}, p.Offset)
}

// Summary answers the catalogue's counts and filters.
func (s *RunsService) Summary(ctx context.Context, opts ...RequestOption) (*RunCatalogSummaryView, error) {
	return s.client.Raw.GetRunCatalogSummary(ctx, opts...)
}

// StatusCounts answers how many runs are in each status.
func (s *RunsService) StatusCounts(ctx context.Context, opts ...RequestOption) (*RunStatusCountsView, error) {
	return s.client.Raw.GetRunStatusCounts(ctx, opts...)
}

// Search answers the unified search over the organization's runs (params may be nil).
func (s *RunsService) Search(ctx context.Context, params *SearchRunsParams, opts ...RequestOption) (*ServiceSearchResults, error) {
	var p SearchRunsParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.SearchRuns(ctx, p, opts...)
}

// Get answers one run as it is now: its status, its failure when it failed, its limits, attempts and plan.
func (s *RunsService) Get(ctx context.Context, runID string, opts ...RequestOption) (*RunDetailView, error) {
	return s.client.Raw.GetRun(ctx, GetRunParams{ID: runID}, opts...)
}

// Overview answers the run page's overview.
func (s *RunsService) Overview(ctx context.Context, runID string, opts ...RequestOption) (*RunOverviewView, error) {
	return s.client.Raw.GetRunOverview(ctx, GetRunOverviewParams{ID: runID}, opts...)
}

// Pause pauses a training run before its next step. The run holds on the same machine, which stays rented and billed;
// time paused counts toward its time limit, and a pause longer than 2 hours stops the run with a save. Only a run that
// still trains can pause. To stop paying, Cancel instead.
func (s *RunsService) Pause(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.PauseRun(ctx, PauseRunParams{ID: runID}, opts...)
}

// Resume ends a pause: the run goes on from the step where it held, on the machine it kept, under the limits it already
// has (its spend cap, and its time limit, which SetTimeLimit changes); the API takes no new limit here. A held trial is
// continued with Trials.Continue instead. Not repeated on a lost answer.
func (s *RunsService) Resume(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.ResumeRun(ctx, ResumeRunParams{ID: runID}, opts...)
}

// Cancel stops the run at once, in whatever phase it is, and gives its machine back: it ends stopped (stop reason
// user), with every save it uploaded kept. A stopped run can be relaunched from its last save.
func (s *RunsService) Cancel(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.CancelRun(ctx, CancelRunParams{ID: runID}, opts...)
}

// SaveNow asks the training run for a save at its next step (it spends machine time and storage, as training does).
func (s *RunsService) SaveNow(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.SaveRunNow(ctx, SaveRunNowParams{ID: runID}, opts...)
}

// EvaluateNow asks the training run for an evaluation at its next step.
func (s *RunsService) EvaluateNow(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.EvaluateRunNow(ctx, EvaluateRunNowParams{ID: runID}, opts...)
}

// SetTimeLimit sets the run's time limit, in minutes, while it is queued or trains.
func (s *RunsService) SetTimeLimit(ctx context.Context, runID string, maxDurationMinutes int, opts ...RequestOption) error {
	body := ChangeRunTimeLimitRequest{MaxDurationMinutes: Ptr(maxDurationMinutes)}
	return s.client.Raw.ChangeRunTimeLimit(ctx, ChangeRunTimeLimitParams{ID: runID, Body: &body}, opts...)
}

// Rename renames the run.
func (s *RunsService) Rename(ctx context.Context, runID, name string, opts ...RequestOption) error {
	return s.client.Raw.RenameRun(ctx, RenameRunParams{ID: runID, Body: &RenameRunRequest{Name: Ptr(name)}}, opts...)
}

// Notes sets what the run is filed under (Tags) and what its person expects of it (Hypothesis), in any state.
func (s *RunsService) Notes(ctx context.Context, runID string, notes AnnotateRunRequest, opts ...RequestOption) error {
	return s.client.Raw.AnnotateRun(ctx, AnnotateRunParams{ID: runID, Body: &notes}, opts...)
}

// Delete deletes an ended run and its saves.
func (s *RunsService) Delete(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.DeleteRun(ctx, DeleteRunParams{ID: runID}, opts...)
}

// Cost answers what the run cost so far and what it is expected to cost.
func (s *RunsService) Cost(ctx context.Context, runID string, opts ...RequestOption) (*RunCostView, error) {
	return s.client.Raw.GetRunCost(ctx, GetRunCostParams{ID: runID}, opts...)
}

// CostCurve answers the run's cost over time.
func (s *RunsService) CostCurve(ctx context.Context, runID string, opts ...RequestOption) (*RunCostCurveView, error) {
	return s.client.Raw.GetRunCostCurve(ctx, GetRunCostCurveParams{ID: runID}, opts...)
}

// Intelligence answers what the platform found in the run as it trains.
func (s *RunsService) Intelligence(ctx context.Context, runID string, opts ...RequestOption) (*RunIntelligenceView, error) {
	return s.client.Raw.GetRunIntelligence(ctx, GetRunIntelligenceParams{ID: runID}, opts...)
}

// Facts answers the run's facts: what it trained, on what, and how.
func (s *RunsService) Facts(ctx context.Context, runID string, opts ...RequestOption) (*RunFactsView, error) {
	return s.client.Raw.GetRunFacts(ctx, GetRunFactsParams{ID: runID}, opts...)
}

// Lifecycle answers the run's lifecycle: every machine attempt and what happened in it.
func (s *RunsService) Lifecycle(ctx context.Context, runID string, opts ...RequestOption) (*RunLifecycleView, error) {
	return s.client.Raw.GetRunLifecycle(ctx, GetRunLifecycleParams{ID: runID}, opts...)
}

// LifecycleSource answers the record behind one event (seq) of an attempt (leaseID) of the lifecycle.
func (s *RunsService) LifecycleSource(ctx context.Context, runID, leaseID string, seq int, opts ...RequestOption) (*RunLifecycleSourceView, error) {
	return s.client.Raw.GetRunLifecycleSource(ctx, GetRunLifecycleSourceParams{ID: runID, LeaseID: leaseID, Seq: seq}, opts...)
}

// Preparation answers how the run's preparation went: the data, the model, the machine.
func (s *RunsService) Preparation(ctx context.Context, runID string, opts ...RequestOption) (*RunPreparationView, error) {
	return s.client.Raw.GetRunPreparation(ctx, GetRunPreparationParams{ID: runID}, opts...)
}

// Provenance answers where the run's inputs came from.
func (s *RunsService) Provenance(ctx context.Context, runID string, opts ...RequestOption) (*RunProvenanceView, error) {
	return s.client.Raw.GetRunProvenance(ctx, GetRunProvenanceParams{ID: runID}, opts...)
}

// Verification answers the checks of the run's result.
func (s *RunsService) Verification(ctx context.Context, runID string, opts ...RequestOption) (*RunVerificationView, error) {
	return s.client.Raw.GetRunVerification(ctx, GetRunVerificationParams{ID: runID}, opts...)
}

// Vram answers the card memory the run used over time.
func (s *RunsService) Vram(ctx context.Context, runID string, opts ...RequestOption) ([]VramSampleView, error) {
	return s.client.Raw.GetRunVram(ctx, GetRunVramParams{ID: runID}, opts...)
}

// Card answers the machine's samples over the run (memory, load, temperature, power), in buckets buckets (0: the API's
// default).
func (s *RunsService) Card(ctx context.Context, runID string, buckets int, opts ...RequestOption) ([]CardSampleView, error) {
	params := GetRunCardParams{ID: runID}
	if buckets > 0 {
		params.Buckets = Ptr(buckets)
	}
	return s.client.Raw.GetRunCard(ctx, params, opts...)
}

// Iterations answers the run's iterations and their proof runs (params may be nil; its ID is set from runID).
func (s *RunsService) Iterations(ctx context.Context, runID string, params *GetRunIterationsParams, opts ...RequestOption) (*RunIterationsView, error) {
	var p GetRunIterationsParams
	if params != nil {
		p = *params
	}
	p.ID = runID
	return s.client.Raw.GetRunIterations(ctx, p, opts...)
}

// Storage answers the storage the organization's runs take (params may be nil).
func (s *RunsService) Storage(ctx context.Context, params *ListRunStorageParams, opts ...RequestOption) (*RunStorageListView, error) {
	var p ListRunStorageParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.ListRunStorage(ctx, p, opts...)
}

// Telemetry answers the training runs' latest machine samples.
func (s *RunsService) Telemetry(ctx context.Context, opts ...RequestOption) ([]RunTelemetryView, error) {
	return s.client.Raw.ListRunTelemetry(ctx, opts...)
}

// Throughput answers the training runs' throughput.
func (s *RunsService) Throughput(ctx context.Context, opts ...RequestOption) ([]RunThroughputView, error) {
	return s.client.Raw.ListRunThroughput(ctx, opts...)
}

// SpendAnalytics answers the organization's training spend by day, person and model (params may be nil). Scope
// billing:read.
func (s *RunsService) SpendAnalytics(ctx context.Context, params *GetOrganizationSpendAnalyticsParams, opts ...RequestOption) (*SpendAnalyticsView, error) {
	var p GetOrganizationSpendAnalyticsParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.GetOrganizationSpendAnalytics(ctx, p, opts...)
}

// DatasetResults answers what the runs trained on a dataset achieved.
func (s *RunsService) DatasetResults(ctx context.Context, datasetID string, opts ...RequestOption) (*DatasetRunResultsView, error) {
	return s.client.Raw.ListDatasetRunResults(ctx, ListDatasetRunResultsParams{DatasetID: datasetID}, opts...)
}

// CustomFunctionsAdmission answers whether the organization's runs may use custom loss and reward functions.
func (s *RunsService) CustomFunctionsAdmission(ctx context.Context, opts ...RequestOption) (*CustomFunctionsAdmissionView, error) {
	return s.client.Raw.GetCustomFunctionsAdmission(ctx, opts...)
}

// OpenSupportRequest opens a support request about a run.
func (s *RunsService) OpenSupportRequest(ctx context.Context, request OpenSupportRequestRequest, opts ...RequestOption) (*SupportRequestView, error) {
	return s.client.Raw.OpenSupportRequest(ctx, OpenSupportRequestParams{Body: &request}, opts...)
}

// SupportRequests answers the caller's support requests.
func (s *RunsService) SupportRequests(ctx context.Context, opts ...RequestOption) ([]SupportRequestView, error) {
	return s.client.Raw.ListSupportRequests(ctx, opts...)
}
