package sigvard

import (
	"context"
	"io"
)

// The methods of client.Runs.Exports: a run's data out of the platform. Scope exports:write.

// trackingTerminal holds the statuses an export to a tracker ends in.
var trackingTerminal = []string{"completed", "failed"}

// Manifest answers what the run's export holds: its settings, data, saves and their files.
func (s *RunExportsService) Manifest(ctx context.Context, runID string, opts ...RequestOption) (*RunExportManifestView, error) {
	return s.client.Raw.GetRunExportManifest(ctx, GetRunExportManifestParams{ID: runID}, opts...)
}

// Metrics answers the run's metrics as a CSV file, layout long (a row per point) or wide (a row per step); empty takes
// the API's default. The caller closes the file.
func (s *RunExportsService) Metrics(ctx context.Context, runID, layout string, opts ...RequestOption) (io.ReadCloser, error) {
	args := &RequestArgs{Path: map[string]any{"id": runID}, Query: map[string]any{}}
	if layout != "" {
		args.Query["layout"] = layout
	}
	var file io.ReadCloser
	err := s.client.do(ctx, "ExportRunMetrics", args, &file, append(append([]RequestOption(nil), opts...), WithFileAnswer()))
	return file, err
}

// ToMlflow sends the run's metrics to an MLflow server; follow it with WaitForTracking.
func (s *RunExportsService) ToMlflow(ctx context.Context, runID string, request ExportRunToMlflowRequest, opts ...RequestOption) (*TrackingExportView, error) {
	return s.client.Raw.ExportRunToMlflow(ctx, ExportRunToMlflowParams{ID: runID, Body: &request}, opts...)
}

// ToWandb sends the run's metrics to Weights & Biases; follow it with WaitForTracking.
func (s *RunExportsService) ToWandb(ctx context.Context, runID string, request ExportRunToWandbRequest, opts ...RequestOption) (*TrackingExportView, error) {
	return s.client.Raw.ExportRunToWandb(ctx, ExportRunToWandbParams{ID: runID, Body: &request}, opts...)
}

// Tracking answers the run's exports to trackers.
func (s *RunExportsService) Tracking(ctx context.Context, runID string, opts ...RequestOption) ([]TrackingExportView, error) {
	return s.client.Raw.ListTrackingExports(ctx, ListTrackingExportsParams{ID: runID}, opts...)
}

// GetTracking answers one export to a tracker.
func (s *RunExportsService) GetTracking(ctx context.Context, runID, exportID string, opts ...RequestOption) (*TrackingExportView, error) {
	return s.client.Raw.GetTrackingExport(ctx, GetTrackingExportParams{ID: runID, ExportID: exportID}, opts...)
}

// WaitForTracking waits until an export to a tracker is completed (or what options.Until names) and answers it,
// following run:{id}:export-tracking; a failed export answers an *UnexpectedStatusError carrying it. The deadline is
// the context's.
func (s *RunExportsService) WaitForTracking(ctx context.Context, runID, exportID string, options *TrackingWaitOptions) (*TrackingExportView, error) {
	spec := runJobSpec[*TrackingExportView]{
		read: func(ctx context.Context) (*TrackingExportView, error) { return s.GetTracking(ctx, runID, exportID) },
		status: func(export *TrackingExportView) string {
			if export == nil {
				return ""
			}
			return export.Status
		},
		terminal:  trackingTerminal,
		describe:  "tracker export " + exportID,
		subscribe: s.client.topicChanges(TopicRunExportTracking.Pattern, runID),
		fallback:  "completed",
	}
	if options != nil {
		spec.until = options.Until
		spec.untilFunc = options.UntilFunc
		spec.onUpdate = options.OnUpdate
		spec.pollInterval = options.PollInterval
		spec.maxPollInterval = options.MaxPollInterval
	}
	return runJobWait(ctx, spec)
}
