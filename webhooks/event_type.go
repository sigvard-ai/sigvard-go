package webhooks

import "strings"

// EventType is an event's type, the body's type and the X-Sigvard-Event header. It is an open set: a type added after
// this SDK version still verifies and is answered as it came; handle a type you do not know by ignoring it. The
// constants are every type there is today, and, all but EventWebhookTest, the names a webhook's kinds take.
type EventType string

// The types of a run's events.
const (
	EventRunStarted          EventType = "run.started"
	EventRunCheckpointSaved  EventType = "run.checkpoint_saved"
	EventRunCompleted        EventType = "run.completed"
	EventRunFailed           EventType = "run.failed"
	EventRunStoppedTimeLimit EventType = "run.stopped.time_limit"
	EventRunStoppedSpendCap  EventType = "run.stopped.spend_cap"
	EventRunLaunchRefused    EventType = "run.launch_refused"
	EventRunPaused           EventType = "run.paused"
	EventRunOverfitting      EventType = "run.overfitting"
	EventRunDiverged         EventType = "run.diverged"
)

// The types of a post-training flow's events.
const (
	EventFlowStageCompleted  EventType = "flow.stage_completed"
	EventFlowStageFailed     EventType = "flow.stage_failed"
	EventFlowGateFailed      EventType = "flow.gate_failed"
	EventFlowApprovalAwaited EventType = "flow.approval_awaited"
	EventFlowBudget80        EventType = "flow.budget_80"
	EventFlowBudget100       EventType = "flow.budget_100"
	EventFlowEnded           EventType = "flow.ended"
)

// The types of the events the organization's account, plan and storage tell.
const (
	EventBillingBalanceLow          EventType = "billing.balance_low"
	EventBillingBalanceNegative     EventType = "billing.balance_negative"
	EventBillingOverHold            EventType = "billing.over_hold"
	EventBillingPlanRenewalUpcoming EventType = "billing.plan_renewal_upcoming"
	EventBillingPlanRenewed         EventType = "billing.plan_renewed"
	EventBillingPlanPaymentFailed   EventType = "billing.plan_payment_failed"
	EventBillingPlanGraceEnding     EventType = "billing.plan_grace_ending"
	EventBillingPlanEnded           EventType = "billing.plan_ended"
	EventBillingPlanCanceled        EventType = "billing.plan_canceled"
	EventBillingStorageNearlyFull   EventType = "billing.storage_nearly_full"
	EventBillingStorageOver         EventType = "billing.storage_over"
	EventBillingAutoTopUpFailed     EventType = "billing.auto_top_up_failed"
)

// An inference endpoint started serving, and the event sent to try a webhook (client.Webhooks.Test).
const (
	EventEndpointReady EventType = "endpoint.ready"
	EventWebhookTest   EventType = "webhook.test"
)

// IsRun is true for a run's event: Event.Run is set.
func (t EventType) IsRun() bool { return strings.HasPrefix(string(t), "run.") }

// IsFlow is true for a post-training flow's event: Event.Flow is set.
func (t EventType) IsFlow() bool { return strings.HasPrefix(string(t), "flow.") }

// IsBilling is true for a money event: Event.Billing is set.
func (t EventType) IsBilling() bool { return strings.HasPrefix(string(t), "billing.") }

// IsEndpoint is true for an inference endpoint's event: Event.Endpoint is set.
func (t EventType) IsEndpoint() bool { return strings.HasPrefix(string(t), "endpoint.") }
