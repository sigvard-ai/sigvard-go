package sigvard

// HubPushDraftQuery is what Checkpoints.Hub.Draft drafts: nil fields are left to the platform.
type HubPushDraftQuery struct {
	// Variant is the form of the save that would be pushed.
	Variant *string
	// IncludeDataset names the training dataset in the card.
	IncludeDataset *bool
}
