package sigvard

import (
	"context"
	"io"
	"time"
)

// The methods of client.Flows, the Go form of the TypeScript SDK's FlowsResource: pipelines the
// platform runs, so they outlive the program, wait for a person, or run on a schedule. Build one with NewFlow (or
// Builder), check it, create it, launch it within its budget, follow its runs and timeline. Scopes flows:read and
// flows:write.

// Builder starts a flow's document named name (empty: no name), as NewFlow does.
func (s *FlowsService) Builder(name string) *FlowBuilder {
	builder := NewFlow()
	if name != "" {
		builder.Name(name)
	}
	return builder
}

// List answers the organization's flows.
func (s *FlowsService) List(ctx context.Context, opts ...RequestOption) ([]FlowView, error) {
	return s.client.Raw.ListFlows(ctx, opts...)
}

// Get answers one flow with its graph, settings and problems.
func (s *FlowsService) Get(ctx context.Context, flowID string, opts ...RequestOption) (*FlowView, error) {
	return s.client.Raw.GetFlow(ctx, GetFlowParams{ID: flowID}, opts...)
}

// Create creates a flow (from NewFlow()...Build() or by hand). Nothing runs until Launch.
func (s *FlowsService) Create(ctx context.Context, request FlowRequest, opts ...RequestOption) (*FlowView, error) {
	return s.client.Raw.CreateFlow(ctx, CreateFlowParams{Body: &request}, opts...)
}

// Update replaces a flow's name, graph and settings.
func (s *FlowsService) Update(ctx context.Context, flowID string, request FlowRequest, opts ...RequestOption) (*FlowView, error) {
	return s.client.Raw.EditFlow(ctx, EditFlowParams{ID: flowID, Body: &request}, opts...)
}

// Delete deletes a flow.
func (s *FlowsService) Delete(ctx context.Context, flowID string, opts ...RequestOption) error {
	return s.client.Raw.DeleteFlow(ctx, DeleteFlowParams{ID: flowID}, opts...)
}

// Validate checks a graph and its settings without saving them: it answers the problems, none when the flow may run.
func (s *FlowsService) Validate(ctx context.Context, request FlowGraphRequest, opts ...RequestOption) ([]string, error) {
	return s.client.Raw.CheckFlowGraph(ctx, CheckFlowGraphParams{Body: &request}, opts...)
}

// ReadDocument reads a flow document (JSON or YAML text) without importing it: what it holds and what it needs.
func (s *FlowsService) ReadDocument(ctx context.Context, document string, opts ...RequestOption) (*FlowDocumentReadView, error) {
	return s.client.Raw.ReadFlowDocument(ctx, ReadFlowDocumentParams{Body: &FlowDocumentRequest{Document: &document}}, opts...)
}

// Import imports a flow document as a new flow, with its datasets mapped.
func (s *FlowsService) Import(ctx context.Context, request FlowImportRequest, opts ...RequestOption) (*FlowView, error) {
	return s.client.Raw.ImportFlow(ctx, ImportFlowParams{Body: &request}, opts...)
}

// Export answers the flow as a document.
func (s *FlowsService) Export(ctx context.Context, flowID string, opts ...RequestOption) (*FlowDocument, error) {
	return s.client.Raw.ExportFlow(ctx, ExportFlowParams{ID: flowID}, opts...)
}

// ExportFile opens the flow's document as a file, format "json" or "yaml", as an io.ReadCloser the caller closes.
func (s *FlowsService) ExportFile(ctx context.Context, flowID, format string, opts ...RequestOption) (io.ReadCloser, error) {
	var file io.ReadCloser
	args := &RequestArgs{Path: map[string]any{"id": flowID, "format": format}}
	if err := s.client.do(ctx, "DownloadFlowDocument", args, &file, answerAsFile(opts)); err != nil {
		return nil, err
	}
	return file, nil
}

// Contamination answers whether the flow's evaluation data overlaps its training data.
func (s *FlowsService) Contamination(ctx context.Context, flowID string, opts ...RequestOption) (*FlowContaminationView, error) {
	return s.client.Raw.CheckFlowContamination(ctx, CheckFlowContaminationParams{ID: flowID}, opts...)
}

// Plan answers the flow's plan: its stages in order, their machines, time and cost.
func (s *FlowsService) Plan(ctx context.Context, flowID string, opts ...RequestOption) (*FlowPlanView, error) {
	return s.client.Raw.PlanFlow(ctx, PlanFlowParams{ID: flowID}, opts...)
}

// Launch launches the flow. This spends money: its stages rent machines within the flow's budget, which the caller
// names (budget); the SDK reads the flow and refuses the launch, before it is sent, when its budget is another. It is
// not repeated on a lost answer: read Runs.List before trying again. Follow the flow run with Runs.WaitFor.
func (s *FlowsService) Launch(ctx context.Context, flowID string, budget FlowBudget, opts ...RequestOption) (*FlowRunView, error) {
	if err := budget.check("LaunchFlow", "Flow "+flowID); err != nil {
		return nil, err
	}
	current, err := s.Get(ctx, flowID, opts...)
	if err != nil {
		return nil, err
	}
	if err := confirmBudget("LaunchFlow", budget, flowBudgetOf(current), "Flow "+flowID); err != nil {
		return nil, err
	}
	return s.client.Raw.LaunchFlow(ctx, LaunchFlowParams{ID: flowID}, opts...)
}

// Timeline answers the flow's timeline: its edits, launches, stages and decisions.
func (s *FlowsService) Timeline(ctx context.Context, flowID string, opts ...RequestOption) ([]FlowTimelineEntryView, error) {
	return s.client.Raw.GetFlowTimeline(ctx, GetFlowTimelineParams{ID: flowID}, opts...)
}

// FollowTimeline answers the flow's timeline as a stream: what it holds, oldest first, then each new
// entry as flow:{id}:timeline pushes it, with a reconnect's gap read again and nothing given twice. A flow does not
// end, so the stream follows until it is closed or ctx ends; options.NoFollow reads what is there. options may be nil.
// Close the stream when it is no longer read.
func (s *FlowsService) FollowTimeline(ctx context.Context, flowID string, options *FlowTimelineOptions) *Stream[FlowTimelineEntryView] {
	var o FlowTimelineOptions
	if options != nil {
		o = *options
	}
	if o.PollInterval <= 0 {
		o.PollInterval = 5 * time.Second
	}
	feed := newFlowTimelineFeed()
	feed.follow = !o.NoFollow
	feed.pollInterval = o.PollInterval
	feed.read = func(ctx context.Context) ([]FlowTimelineEntryView, error) { return s.Timeline(ctx, flowID) }
	feed.subscribe = func(ctx context.Context, put func(flowFeedEvent)) (func() error, error) {
		return On(ctx, s.client.Events, TopicFlowTimeline, []string{flowID},
			func(entries []FlowTimelineEntryView, _ string) { put(flowFeedEvent{items: entries}) },
			&OnOptions{
				OnReconnect: func() { put(flowFeedEvent{gap: true}) },
				OnError:     func(err error) { put(flowFeedEvent{err: err}) },
				OnEnd:       func() { put(flowFeedEvent{closed: true}) },
			})
	}
	stopWatching := context.AfterFunc(ctx, func() { _ = feed.close() })
	return NewStream(ctx, feed.receive, func() error {
		stopWatching()
		return feed.close()
	})
}

// flowBudgetOf answers a flow's budget, nil for none.
func flowBudgetOf(flow *FlowView) *float64 {
	if flow == nil || flow.Settings == nil {
		return nil
	}
	return flow.Settings.BudgetUsd
}
