package webhooks

// Billing is what a money event tells: the balance, a charge past its reserve, the plan, the storage, the automatic
// top-up. A notice of the plan or the storage names no balance.
type Billing struct {
	// BalanceUsd is the balance after the event, in US dollars; nil for a notice of the plan or the storage.
	BalanceUsd *float64 `json:"balanceUsd"`
	// ThresholdUsd is the line a low balance fell below; nil for any other type.
	ThresholdUsd *float64 `json:"thresholdUsd"`
	// OverUsd is what a run or export was charged past its reserve (billing.over_hold); nil otherwise.
	OverUsd *float64 `json:"overUsd"`
	// HeldUsd is what its reserve held (billing.over_hold); nil otherwise.
	HeldUsd *float64 `json:"heldUsd"`
	// SubjectKind is what was charged past its reserve: Run, ModelExport, StageEvaluation, StageMerge, ...; nil
	// otherwise.
	SubjectKind *string `json:"subjectKind"`
	SubjectID   *string `json:"subjectId"`
	// Title is what happened, in a few words.
	Title string `json:"title"`
	// Texts is what it is, and what to do about it.
	Texts []string `json:"texts"`
	// Plan is set only in the plan's events.
	Plan *BillingPlan `json:"plan"`
	// Storage is set only in the storage's events.
	Storage *BillingStorage `json:"storage"`
}
