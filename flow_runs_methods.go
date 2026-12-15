package sigvard

import (
	"context"
	"io"
)

// The methods of client.Flows.Runs, the Go form of the TypeScript SDK's FlowRunsResource: a
// flow's runs, followed, paused, resumed, cancelled, and the runs that follow an ended one. Scopes flows:read and
// flows:write.

// flowRunTerminal holds the statuses a flow run ends in.
var flowRunTerminal = []string{"completed", "failed", "cancelled", "stopped"}

// List answers a flow's runs.
func (s *FlowRunsService) List(ctx context.Context, flowID string, opts ...RequestOption) ([]FlowRunView, error) {
	return s.client.Raw.ListFlowRuns(ctx, ListFlowRunsParams{ID: flowID}, opts...)
}

// Get answers one flow run with its stages, cost and timeline.
func (s *FlowRunsService) Get(ctx context.Context, flowRunID string, opts ...RequestOption) (*FlowRunView, error) {
	return s.client.Raw.GetFlowRun(ctx, GetFlowRunParams{ID: flowRunID}, opts...)
}

// Pause pauses a flow run: no new stage starts.
func (s *FlowRunsService) Pause(ctx context.Context, flowRunID string, opts ...RequestOption) (*FlowRunView, error) {
	return s.client.Raw.PauseFlowRun(ctx, PauseFlowRunParams{ID: flowRunID}, opts...)
}

// Resume resumes a paused flow run, within its budget.
func (s *FlowRunsService) Resume(ctx context.Context, flowRunID string, opts ...RequestOption) (*FlowRunView, error) {
	return s.client.Raw.ResumeFlowRun(ctx, ResumeFlowRunParams{ID: flowRunID}, opts...)
}

// Cancel cancels a flow run and the stages it runs.
func (s *FlowRunsService) Cancel(ctx context.Context, flowRunID string, opts ...RequestOption) (*FlowRunView, error) {
	return s.client.Raw.CancelFlowRun(ctx, CancelFlowRunParams{ID: flowRunID}, opts...)
}

// CancelBranch cancels one branch of a flow run, from a stage on; request may be nil.
func (s *FlowRunsService) CancelBranch(ctx context.Context, flowRunID, stage string, request *FlowBranchCancelRequest, opts ...RequestOption) (*FlowRunView, error) {
	if request == nil {
		request = &FlowBranchCancelRequest{}
	}
	return s.client.Raw.CancelFlowBranch(ctx, CancelFlowBranchParams{ID: flowRunID, Stage: stage, Body: request}, opts...)
}

// Rerun runs an ended flow run again at its pins, with the run's own graph and settings: only params.Note is sent,
// and params.Settings, Stage and Name are not read. This spends money, within the budget the caller names
// (params.FlowBudget), checked against the run's own budget before anything is sent.
func (s *FlowRunsService) Rerun(ctx context.Context, flowRunID string, params FlowFollowParams, opts ...RequestOption) (*FlowRunView, error) {
	what := "The rerun of flow run " + flowRunID
	if err := params.FlowBudget.check("RerunFlowRun", what); err != nil {
		return nil, err
	}
	actual, err := s.budgetOf(ctx, flowRunID, opts)
	if err != nil {
		return nil, err
	}
	if err := confirmBudget("RerunFlowRun", params.FlowBudget, actual, what); err != nil {
		return nil, err
	}
	return s.client.Raw.RerunFlowRun(ctx, RerunFlowRunParams{ID: flowRunID, Body: &FlowFollowRequest{Note: params.Note}}, opts...)
}

// ResumeFrom starts an ended flow run again from params.Stage; the stages before it keep their outputs. This spends
// money, within the budget the caller names (params.FlowBudget, checked against the Settings sent, or the run's own
// without them) before anything is sent.
func (s *FlowRunsService) ResumeFrom(ctx context.Context, flowRunID string, params FlowFollowParams, opts ...RequestOption) (*FlowRunView, error) {
	if err := s.follow(ctx, "ResumeFlowRunFromStage", flowRunID, params, "The resume", opts); err != nil {
		return nil, err
	}
	return s.client.Raw.ResumeFlowRunFromStage(ctx, ResumeFlowRunFromStageParams{ID: flowRunID, Body: followRequestOf(params)}, opts...)
}

// Fork forks an ended flow run into a new flow from params.Stage. This spends money, within the budget the caller
// names (params.FlowBudget, checked against the Settings sent, or the run's own without them) before anything is sent.
func (s *FlowRunsService) Fork(ctx context.Context, flowRunID string, params FlowFollowParams, opts ...RequestOption) (*FlowRunView, error) {
	if err := s.follow(ctx, "ForkFlowRun", flowRunID, params, "The fork", opts); err != nil {
		return nil, err
	}
	return s.client.Raw.ForkFlowRun(ctx, ForkFlowRunParams{ID: flowRunID, Body: followRequestOf(params)}, opts...)
}

// Compare compares two flow runs stage by stage.
func (s *FlowRunsService) Compare(ctx context.Context, flowRunID, otherFlowRunID string, opts ...RequestOption) (*FlowRunsComparedView, error) {
	return s.client.Raw.CompareFlowRuns(ctx, CompareFlowRunsParams{ID: flowRunID, Other: otherFlowRunID}, opts...)
}

// Lineage answers the runs a flow run came from and led to.
func (s *FlowRunsService) Lineage(ctx context.Context, flowRunID string, opts ...RequestOption) (*FlowRunLineageView, error) {
	return s.client.Raw.GetFlowRunLineage(ctx, GetFlowRunLineageParams{ID: flowRunID}, opts...)
}

// Proof answers the flow run's proof report.
func (s *FlowRunsService) Proof(ctx context.Context, flowRunID string, opts ...RequestOption) (*TrainingProofReportResponse, error) {
	return s.client.Raw.GetFlowProofReport(ctx, GetFlowProofReportParams{ID: flowRunID}, opts...)
}

// ProofFile opens the flow run's proof report as a file, format "json" or "pdf", as an io.ReadCloser the caller
// closes.
func (s *FlowRunsService) ProofFile(ctx context.Context, flowRunID, format string, opts ...RequestOption) (io.ReadCloser, error) {
	var file io.ReadCloser
	args := &RequestArgs{Path: map[string]any{"id": flowRunID, "format": format}}
	if err := s.client.do(ctx, "DownloadFlowProofReport", args, &file, answerAsFile(opts)); err != nil {
		return nil, err
	}
	return file, nil
}

// WaitFor waits until the flow run is completed (or what options.Until names), following flow:{id}:runs; a flow run
// that ends failed, cancelled or stopped answers an *UnexpectedStatusError carrying it. options may be nil. Ending the
// wait never stops the flow run.
func (s *FlowRunsService) WaitFor(ctx context.Context, flowRunID string, options *FlowRunWaitOptions) (*FlowRunView, error) {
	var o FlowRunWaitOptions
	if options != nil {
		o = *options
	}
	job := statusWait[*FlowRunView]{
		read: func(ctx context.Context) (*FlowRunView, error) { return s.Get(ctx, flowRunID) },
		status: func(run *FlowRunView) string {
			if run == nil {
				return ""
			}
			return run.Status
		},
		terminal: flowRunTerminal,
		describe: "flow run " + flowRunID,
		// The topic is the flow's: the run is read once to learn its flow, and the wait polls when that fails.
		subscribe: func(ctx context.Context, changed func()) (func(), error) {
			run, err := s.Get(ctx, flowRunID)
			if err != nil || run == nil || run.FlowID == "" {
				return func() {}, nil
			}
			return s.client.topicChanges(TopicFlowRuns.Pattern, run.FlowID)(ctx, changed)
		},
	}
	return waitForStatus(ctx, job, o.Until, o.UntilFunc, []string{"completed"}, o.OnUpdate, o.PollInterval, o.MaxPollInterval)
}

// follow checks the budget of a resume or a fork: against the settings sent, or the run's own without them.
func (s *FlowRunsService) follow(ctx context.Context, operationID, flowRunID string, params FlowFollowParams, what string, opts []RequestOption) error {
	what += " of flow run " + flowRunID
	if err := params.FlowBudget.check(operationID, what); err != nil {
		return err
	}
	var actual *float64
	if params.Settings != nil {
		actual = params.Settings.BudgetUsd
	} else {
		budget, err := s.budgetOf(ctx, flowRunID, opts)
		if err != nil {
			return err
		}
		actual = budget
	}
	return confirmBudget(operationID, params.FlowBudget, actual, what)
}

// budgetOf reads a flow run's budget, nil when it has none (the API answers null).
func (s *FlowRunsService) budgetOf(ctx context.Context, flowRunID string, opts []RequestOption) (*float64, error) {
	var run struct {
		Budget *float64 `json:"budget"`
	}
	args := &RequestArgs{Path: map[string]any{"id": flowRunID}}
	if err := s.client.do(ctx, "GetFlowRun", args, &run, opts); err != nil {
		return nil, err
	}
	return run.Budget, nil
}

// followRequestOf answers the body of a rerun, a resume or a fork: the params without the budget, which is checked
// and not sent.
func followRequestOf(params FlowFollowParams) *FlowFollowRequest {
	return &FlowFollowRequest{Stage: params.Stage, Settings: params.Settings, Name: params.Name, Note: params.Note}
}
