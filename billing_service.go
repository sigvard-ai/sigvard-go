package sigvard

// BillingService holds money: balance, spend, activity, statements, receipts, plans, storage and top-ups. Reading
// needs billing:read; every method that spends or commits money needs the owner-only billing:pay, says so and takes
// the amount explicitly.
//
// Its methods are written in files of their own beside this one; an operation it does not wrap stays reachable
// through client.Raw and client.Request.
type BillingService struct {
	client *Client
	// Receipts: Receipts of payments and of plan payments: read, as PDF, or mailed again.
	Receipts *BillingReceiptsService
	// Subscription: The subscription: read it and preview a change; with billing:pay, subscribe, change, keep, cancel or
	// resume (these spend or commit money).
	Subscription *BillingSubscriptionService
	// Storage: Storage: use, history, a fresh measurement, the packs, and (spends money) setting a pack.
	Storage *BillingStorageService
	// TopUps: Top-ups: the terms, the list, one of them, starting one and waiting for its payment.
	TopUps *BillingTopUpsService
	// AutoTopUp: Automatic top-ups: read, and (owner-only billing:pay, spends money) set.
	AutoTopUp *BillingAutoTopUpService
	// Settings: Billing settings and profile: read, and (owner-only billing:pay) change.
	Settings *BillingSettingsService
	// Notices: Billing notices: the list, and marking them read or unread.
	Notices *BillingNoticesService
	// Public: The public card catalogue and pricing, which need no key.
	Public *BillingPublicService
}

func newBillingService(c *Client) *BillingService {
	return &BillingService{client: c, Receipts: newBillingReceiptsService(c), Subscription: newBillingSubscriptionService(c), Storage: newBillingStorageService(c), TopUps: newBillingTopUpsService(c), AutoTopUp: newBillingAutoTopUpService(c), Settings: newBillingSettingsService(c), Notices: newBillingNoticesService(c), Public: newBillingPublicService(c)}
}
