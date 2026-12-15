package sigvard

import "context"

// The methods of client.Checkpoints.Exports, the Go form of the TypeScript SDK's
// CheckpointExportsResource: a save's exports to other formats (GGUF and the like). Scope exports:write.

// exportTerminal holds the statuses an export ends in.
var exportTerminal = []string{"completed", "failed", "stopped"}

// List answers what the save can be exported as, and its exports so far.
func (s *CheckpointExportsService) List(ctx context.Context, runID, save string, opts ...RequestOption) (*CheckpointExportsView, error) {
	return s.client.Raw.ListCheckpointExports(ctx, ListCheckpointExportsParams{RunID: runID, Name: save}, opts...)
}

// Quote answers what an export costs and takes, on the offer named or the one the platform would price.
func (s *CheckpointExportsService) Quote(ctx context.Context, runID, save string, query ExportQuoteQuery, opts ...RequestOption) (*ModelExportQuoteView, error) {
	return s.client.Raw.GetModelExportQuote(ctx, GetModelExportQuoteParams{RunID: runID, Name: save, Format: query.Format,
		Quantization: query.Quantization, OfferID: query.OfferID}, opts...)
}

// Start starts an export. Every export rents a card and spends money: the offer named (OfferID), or with
// CheapestOffer the cheapest card that runs it when it starts; one of them is required, and a call without it or
// without the format is refused before anything is sent. Read Quote first. It is not repeated on a lost answer: read
// List before trying again. Follow it with WaitFor.
func (s *CheckpointExportsService) Start(ctx context.Context, runID, save string, params StartExportParams, opts ...RequestOption) (*ModelExportView, error) {
	if params.Format == "" {
		return nil, invalidFor("ExportCheckpoint", "Give format: a call that spends money names it.")
	}
	if params.OfferID == nil && !params.CheapestOffer {
		return nil, invalidFor("ExportCheckpoint", "Give offerId: the offer the export rents, or CheapestOffer for the cheapest card that runs it.")
	}
	if params.OfferID != nil && params.CheapestOffer {
		return nil, invalidFor("ExportCheckpoint", "Give offerId or CheapestOffer, not both.")
	}
	body := &ExportCheckpointRequest{Format: &params.Format, Quantization: params.Quantization, OfferID: params.OfferID}
	return s.client.Raw.ExportCheckpoint(ctx, ExportCheckpointParams{RunID: runID, Name: save, Body: body}, opts...)
}

// Cancel stops an export and gives its machine back.
func (s *CheckpointExportsService) Cancel(ctx context.Context, runID, save, exportID string, opts ...RequestOption) (*ModelExportView, error) {
	return s.client.Raw.CancelModelExport(ctx, CancelModelExportParams{RunID: runID, Name: save, ExportID: exportID}, opts...)
}

// Download answers the links to a finished export's files, each with its expiry; Checkpoints.DownloadTo with
// SaveDownloadOptions.ExportID writes them to a folder.
func (s *CheckpointExportsService) Download(ctx context.Context, runID, save, exportID string, opts ...RequestOption) (*CheckpointDownloadView, error) {
	return s.client.Raw.GetModelExportDownload(ctx, GetModelExportDownloadParams{RunID: runID, Name: save, ExportID: exportID}, opts...)
}

// WaitFor waits until an export is completed (or what options.Until names), following run:{id}:exports:{save}; a
// failed or stopped export answers an *UnexpectedStatusError carrying it. options may be nil. Ending the wait never
// stops the export.
func (s *CheckpointExportsService) WaitFor(ctx context.Context, runID, save, exportID string, options *ExportWaitOptions) (*ModelExportView, error) {
	var o ExportWaitOptions
	if options != nil {
		o = *options
	}
	job := statusWait[*ModelExportView]{
		read: func(ctx context.Context) (*ModelExportView, error) {
			list, err := s.List(ctx, runID, save)
			if err != nil {
				return nil, err
			}
			if list != nil {
				for i := range list.Exports {
					if list.Exports[i].ID == exportID {
						return &list.Exports[i], nil
					}
				}
			}
			return nil, &NotFoundError{&ErrorInfo{Message: "No export " + exportID + " of save " + save + ".",
				OperationID: "ListCheckpointExports"}}
		},
		status:    func(export *ModelExportView) string { return export.Status },
		terminal:  exportTerminal,
		describe:  "export " + exportID,
		subscribe: s.client.topicChanges(TopicRunExports.Pattern, runID, save),
	}
	return waitForStatus(ctx, job, o.Until, o.UntilFunc, []string{"completed"}, o.OnUpdate, o.PollInterval, o.MaxPollInterval)
}
