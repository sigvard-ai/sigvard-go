package webhooks

// BillingStorage is what an event of the organization's storage tells.
type BillingStorage struct {
	// Month is the first day of the month it was told in (YYYY-MM-DD): each kind is told once a month.
	Month string `json:"month"`
	// Plan is the plan's name.
	Plan string `json:"plan"`
	// UsedBytes is what the organization kept then.
	UsedBytes int64 `json:"usedBytes"`
	// IncludedBytes is what its plan includes.
	IncludedBytes int64 `json:"includedBytes"`
	// HardCap says whether storage above the plan is refused rather than billed.
	HardCap bool `json:"hardCap"`
	// OverageUnitPriceUsd is what a gigabyte-month above the plan costs, in US dollars; zero under a hard cap.
	OverageUnitPriceUsd float64 `json:"overageUnitPriceUsd"`
}
