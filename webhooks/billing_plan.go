package webhooks

// BillingPlan is what an event of the organization's plan tells.
type BillingPlan struct {
	SubscriptionID string `json:"subscriptionId"`
	// Name is the plan's name.
	Name string `json:"name"`
	// Cycle is monthly or annual.
	Cycle string `json:"cycle"`
	// PriceUsd is what one cycle costs, in US dollars.
	PriceUsd float64 `json:"priceUsd"`
	// On is the day it speaks of: when the plan renews or is paid through, when its grace runs out, when it ended or
	// stops.
	On string `json:"on"`
	// Recovered says, for a paid renewal, whether the plan was past due and is active again.
	Recovered bool `json:"recovered"`
	// Immediately says, for a cancellation, whether the platform canceled it at once.
	Immediately bool `json:"immediately"`
}
