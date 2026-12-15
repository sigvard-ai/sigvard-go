package sigvard

import (
	"context"
	"io"
)

// The methods of client.Checkpoints, the Go form of the TypeScript SDK's CheckpointsResource: a
// run's saves, each named by its run and its name. Scopes runs:read, runs:draft and exports:write.

// List answers the organization's saves, or one run's when runID is not empty.
func (s *CheckpointsService) List(ctx context.Context, runID string, opts ...RequestOption) ([]CheckpointView, error) {
	var params ListMyCheckpointsParams
	if runID != "" {
		params.RunID = &runID
	}
	return s.client.Raw.ListMyCheckpoints(ctx, params, opts...)
}

// Get answers the save of a run at a step, and of a name where the step holds several (empty: not sent).
func (s *CheckpointsService) Get(ctx context.Context, runID string, step int, name string, opts ...RequestOption) (*CheckpointView, error) {
	params := GetMyCheckpointParams{RunID: runID, Step: step}
	if name != "" {
		params.Name = &name
	}
	return s.client.Raw.GetMyCheckpoint(ctx, params, opts...)
}

// Overview answers a save's overview: its scores, files and where it may go.
func (s *CheckpointsService) Overview(ctx context.Context, runID, save string, opts ...RequestOption) (*CheckpointOverviewView, error) {
	return s.client.Raw.GetCheckpointOverview(ctx, GetCheckpointOverviewParams{RunID: runID, Name: save}, opts...)
}

// Pin pins a save, so that retention never removes it.
func (s *CheckpointsService) Pin(ctx context.Context, runID, save string, opts ...RequestOption) error {
	return s.client.Raw.PinCheckpoint(ctx, PinCheckpointParams{RunID: runID, Name: save}, opts...)
}

// Unpin unpins a save.
func (s *CheckpointsService) Unpin(ctx context.Context, runID, save string, opts ...RequestOption) error {
	return s.client.Raw.UnpinCheckpoint(ctx, UnpinCheckpointParams{RunID: runID, Name: save}, opts...)
}

// Pick picks the save as the run's result.
func (s *CheckpointsService) Pick(ctx context.Context, runID, save string, opts ...RequestOption) error {
	return s.client.Raw.PickCheckpoint(ctx, PickCheckpointParams{RunID: runID, Name: save}, opts...)
}

// ClearPick clears the run's picked result.
func (s *CheckpointsService) ClearPick(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.ClearCheckpointPick(ctx, ClearCheckpointPickParams{RunID: runID}, opts...)
}

// Delete deletes a save's files. A save that leads in one of the run's functions is refused with CHECKPOINT_LEADS
// until it is asked again with confirm true; any other save is deleted without it. Checkpoint zero is never deleted.
func (s *CheckpointsService) Delete(ctx context.Context, runID, save string, confirm bool, opts ...RequestOption) (*CheckpointDeletedView, error) {
	params := DeleteCheckpointParams{RunID: runID, Name: save}
	if confirm {
		params.Confirm = &confirm
	}
	return s.client.Raw.DeleteCheckpoint(ctx, params, opts...)
}

// Download answers the links to a save's files, each with its expiry; query may be nil. DownloadTo writes
// them to a folder. Scope exports:write.
func (s *CheckpointsService) Download(ctx context.Context, runID, save string, query *CheckpointDownloadQuery, opts ...RequestOption) (*CheckpointDownloadView, error) {
	params := GetCheckpointDownloadParams{RunID: runID, Name: save}
	if query != nil {
		params.Variant, params.TrainingState = query.Variant, query.TrainingState
	}
	return s.client.Raw.GetCheckpointDownload(ctx, params, opts...)
}

// File opens one file of a save (its card, its settings) as an io.ReadCloser the caller closes; query may be nil.
// Scope exports:write.
func (s *CheckpointsService) File(ctx context.Context, runID, save string, query *CheckpointFileQuery, opts ...RequestOption) (io.ReadCloser, error) {
	args := &RequestArgs{Path: map[string]any{"runId": runID, "name": save}, Query: map[string]any{}}
	if query != nil {
		if query.Variant != nil {
			args.Query["variant"] = *query.Variant
		}
		if query.Path != nil {
			args.Query["path"] = *query.Path
		}
	}
	var file io.ReadCloser
	if err := s.client.do(ctx, "OpenCheckpointFile", args, &file, answerAsFile(opts)); err != nil {
		return nil, err
	}
	return file, nil
}

// AddToModels adds the save to the organization's models, to train on or serve; request may be nil. Scope
// exports:write.
func (s *CheckpointsService) AddToModels(ctx context.Context, runID, save string, request *AddCheckpointToModelsRequest, opts ...RequestOption) (*CheckpointModelView, error) {
	if request == nil {
		request = &AddCheckpointToModelsRequest{}
	}
	return s.client.Raw.AddCheckpointToModels(ctx, AddCheckpointToModelsParams{RunID: runID, Name: save, Body: request}, opts...)
}

// DownloadTo downloads a save, or an export of it (options.ExportID), into the folder dir: it reads
// the save's signed part links, then fetches each file's byte ranges 4 at a time and writes them in place, each range
// fetched again alone after a passing failure, and the links read again when they expired. It answers the platform's
// download view and the paths of the files written; options may be nil. Ending the context stops it; the files written
// so far stay. Scope exports:write.
func (s *CheckpointsService) DownloadTo(ctx context.Context, runID, save, dir string, options *SaveDownloadOptions) (*SaveDownloadResult, error) {
	var o SaveDownloadOptions
	if options != nil {
		o = *options
	}
	read := func(ctx context.Context) (*CheckpointDownloadView, error) {
		if o.ExportID != "" {
			return s.Exports.Download(ctx, runID, save, o.ExportID)
		}
		query := &CheckpointDownloadQuery{}
		if o.Variant != "" {
			query.Variant = &o.Variant
		}
		if o.TrainingState {
			query.TrainingState = &o.TrainingState
		}
		return s.Download(ctx, runID, save, query)
	}
	return downloadSave(ctx, read, dir, o)
}
