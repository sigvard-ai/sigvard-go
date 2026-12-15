package sigvard

import "context"

// The methods of client.Checkpoints.Hub, the Go form of the TypeScript SDK's
// CheckpointHubResource: pushes of a run's saves to a Hugging Face repository, with the caller's write token, which is
// used for the push only. Scope exports:write (reads runs:read).

// hubPushTerminal holds the statuses a push ends in.
var hubPushTerminal = []string{"completed", "failed", "cancelled"}

// CheckAccount checks a write token: whose it is and where it may write.
func (s *CheckpointHubService) CheckAccount(ctx context.Context, request CheckHubAccountRequest, opts ...RequestOption) (*HubAccountView, error) {
	return s.client.Raw.CheckHubAccount(ctx, CheckHubAccountParams{Body: &request}, opts...)
}

// Draft answers what a push of the save would write: the repository, the card, the files. query may be nil.
func (s *CheckpointHubService) Draft(ctx context.Context, runID, save string, query *HubPushDraftQuery, opts ...RequestOption) (*HubPushDraftView, error) {
	params := GetHubPushDraftParams{RunID: runID, Name: save}
	if query != nil {
		params.Variant, params.IncludeDataset = query.Variant, query.IncludeDataset
	}
	return s.client.Raw.GetHubPushDraft(ctx, params, opts...)
}

// Push starts a push of the save; follow it with WaitFor.
func (s *CheckpointHubService) Push(ctx context.Context, runID, save string, request PushCheckpointToHubRequest, opts ...RequestOption) (*HubPushView, error) {
	return s.client.Raw.PushCheckpointToHub(ctx, PushCheckpointToHubParams{RunID: runID, Name: save, Body: &request}, opts...)
}

// List answers the run's pushes.
func (s *CheckpointHubService) List(ctx context.Context, runID string, opts ...RequestOption) ([]HubPushView, error) {
	return s.client.Raw.ListHubPushes(ctx, ListHubPushesParams{RunID: runID}, opts...)
}

// Get answers one push as it is now.
func (s *CheckpointHubService) Get(ctx context.Context, runID, pushID string, opts ...RequestOption) (*HubPushView, error) {
	return s.client.Raw.GetHubPush(ctx, GetHubPushParams{RunID: runID, PushID: pushID}, opts...)
}

// Cancel stops a push.
func (s *CheckpointHubService) Cancel(ctx context.Context, runID, pushID string, opts ...RequestOption) (*HubPushView, error) {
	return s.client.Raw.CancelHubPush(ctx, CancelHubPushParams{RunID: runID, PushID: pushID}, opts...)
}

// Retry tries a failed push again (a Retryable one), with a write token again.
func (s *CheckpointHubService) Retry(ctx context.Context, runID, pushID string, request RetryHubPushRequest, opts ...RequestOption) (*HubPushView, error) {
	return s.client.Raw.RetryHubPush(ctx, RetryHubPushParams{RunID: runID, PushID: pushID, Body: &request}, opts...)
}

// WaitFor waits until a push is completed (or what options.Until names), following run:{id}:hub-pushes; a failed or
// cancelled push answers an *UnexpectedStatusError carrying it. options may be nil.
func (s *CheckpointHubService) WaitFor(ctx context.Context, runID, pushID string, options *HubPushWaitOptions) (*HubPushView, error) {
	var o HubPushWaitOptions
	if options != nil {
		o = *options
	}
	job := statusWait[*HubPushView]{
		read: func(ctx context.Context) (*HubPushView, error) { return s.Get(ctx, runID, pushID) },
		status: func(push *HubPushView) string {
			if push == nil {
				return ""
			}
			return push.Status
		},
		terminal:  hubPushTerminal,
		describe:  "Hub push " + pushID,
		subscribe: s.client.topicChanges(TopicRunHubPushes.Pattern, runID),
	}
	return waitForStatus(ctx, job, o.Until, o.UntilFunc, []string{"completed"}, o.OnUpdate, o.PollInterval, o.MaxPollInterval)
}
