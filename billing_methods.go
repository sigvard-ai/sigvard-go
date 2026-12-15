package sigvard

import (
	"context"
	"encoding/json"
	"io"
)

// The methods of client.Billing and its parts, the Go form of the TypeScript SDK's
// BillingResource. Reading needs billing:read. Every method that spends or commits money needs the owner-only
// billing:pay, says so, takes the amount or the plan explicitly (a call without it is refused before anything is
// sent) and carries the idempotency key its operation takes: give one with WithIdempotencyKey, or the client
// generates one and sends the same on every retry, so a retry never spends twice.

// Balance answers the balance and the account's state at a glance, with the spend of the last months (the API's
// default when params or its Months is nil).
func (s *BillingService) Balance(ctx context.Context, params *GetOrganizationBillingParams, opts ...RequestOption) (*OrganizationBillingHistoryView, error) {
	var p GetOrganizationBillingParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.GetOrganizationBilling(ctx, p, opts...)
}

// Account answers the billing account.
func (s *BillingService) Account(ctx context.Context, opts ...RequestOption) (*CustomerBillingAccountView, error) {
	return s.client.Raw.GetOrganizationBillingAccount(ctx, opts...)
}

// Spend answers the spend over the last days (the API's default when params or its Days is nil).
func (s *BillingService) Spend(ctx context.Context, params *GetOrganizationSpendParams, opts ...RequestOption) (*SpendHistoryView, error) {
	var p GetOrganizationSpendParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.GetOrganizationSpend(ctx, p, opts...)
}

// GpuSpend answers the spend on cards.
func (s *BillingService) GpuSpend(ctx context.Context, opts ...RequestOption) (*GpuSpendView, error) {
	return s.client.Raw.GetOrganizationGpuSpend(ctx, opts...)
}

// Usage answers the usage against the plan's allowances.
func (s *BillingService) Usage(ctx context.Context, opts ...RequestOption) (*OrganizationUsageView, error) {
	return s.client.Raw.GetOrganizationUsage(ctx, opts...)
}

// Activity answers the activity journal as a pager: All(ctx) is every entry as the loop reads it,
// Page(ctx, cursor) one page. params narrows it (its After is where the reading starts; nil: from the first page).
//
//	for entry, err := range client.Billing.Activity(nil).All(ctx) { ... }
func (s *BillingService) Activity(params *ListOrganizationActivityParams, opts ...RequestOption) *Pager[JournalEntryView, string] {
	var p ListOrganizationActivityParams
	if params != nil {
		p = *params
	}
	return ByCursor(func(ctx context.Context, cursor string) ([]JournalEntryView, string, error) {
		page := p
		if cursor != "" {
			page.After = &cursor
		}
		answer, err := s.client.Raw.ListOrganizationActivity(ctx, page, opts...)
		if err != nil || answer == nil {
			return nil, "", err
		}
		return answer.Entries, answer.Next, nil
	})
}

// ActivityEntry answers one activity entry.
func (s *BillingService) ActivityEntry(ctx context.Context, origin, id string, opts ...RequestOption) (*JournalDetailView, error) {
	return s.client.Raw.GetOrganizationActivityEntry(ctx, GetOrganizationActivityEntryParams{Origin: origin, ID: id}, opts...)
}

// ExportActivity answers the activity as a file in format (csv, xlsx, pdf or json), narrowed by the filters of params;
// params.Format is not read, format names the file's format. The caller closes the file.
func (s *BillingService) ExportActivity(ctx context.Context, format string, params *ExportOrganizationActivityParams, opts ...RequestOption) (io.ReadCloser, error) {
	query := map[string]any{}
	if params != nil {
		query = map[string]any{"from": params.From, "to": params.To, "group": params.Group, "status": params.Status,
			"run": params.Run, "min": params.Min, "max": params.Max, "q": params.Q}
	}
	var file io.ReadCloser
	err := s.client.do(ctx, "ExportOrganizationActivity", &RequestArgs{Path: map[string]any{"format": format}, Query: query}, &file, fileAnswer(opts))
	return file, err
}

// Ledger answers the ledger, newest first, as a pager: All(ctx) is every entry as the loop reads it,
// Page(ctx, cursor) one page. params sets the page size (Limit) and where the reading starts (Before; nil: the newest
// entry).
func (s *BillingService) Ledger(params *ListOrganizationBillingLedgerParams, opts ...RequestOption) *Pager[LedgerEntryView, int] {
	var p ListOrganizationBillingLedgerParams
	if params != nil {
		p = *params
	}
	return NewPager(func(ctx context.Context, before *int) (Page[LedgerEntryView, int], error) {
		page := p
		if before != nil {
			page.Before = before
		}
		answer, err := s.client.Raw.ListOrganizationBillingLedger(ctx, page, opts...)
		if err != nil || answer == nil {
			return Page[LedgerEntryView, int]{}, err
		}
		result := Page[LedgerEntryView, int]{Items: answer.Entries}
		if answer.NextBefore != nil && *answer.NextBefore != 0 {
			result.Next = answer.NextBefore
		}
		return result, nil
	}, p.Before)
}

// LedgerEntry answers one ledger entry, by its id (a GUID). A LedgerEntryView of Ledger carries no id: take it from
// an activity row whose Origin is Ledger (the ID of a JournalEntryView that Activity answers).
func (s *BillingService) LedgerEntry(ctx context.Context, entryID string, opts ...RequestOption) (*CustomerLedgerEntryDetailView, error) {
	return s.client.Raw.GetOrganizationBillingLedgerEntry(ctx, GetOrganizationBillingLedgerEntryParams{EntryID: entryID}, opts...)
}

// History answers the billing history as a CSV file. The caller closes it.
func (s *BillingService) History(ctx context.Context, opts ...RequestOption) (io.ReadCloser, error) {
	var file io.ReadCloser
	err := s.client.do(ctx, "DownloadOrganizationBillingHistory", nil, &file, fileAnswer(opts))
	return file, err
}

// Statement answers the statement of a month (YYYY-MM).
func (s *BillingService) Statement(ctx context.Context, month string, opts ...RequestOption) (*OrganizationStatementView, error) {
	return s.client.Raw.GetOrganizationBillingStatement(ctx, GetOrganizationBillingStatementParams{Month: month}, opts...)
}

// StatementFile answers the statement of a month (YYYY-MM) as a file in format: csv or html (the API refuses any
// other). The caller closes it.
func (s *BillingService) StatementFile(ctx context.Context, month, format string, opts ...RequestOption) (io.ReadCloser, error) {
	var file io.ReadCloser
	err := s.client.do(ctx, "DownloadOrganizationBillingStatement", &RequestArgs{Path: map[string]any{"month": month, "format": format}}, &file, fileAnswer(opts))
	return file, err
}

// SubjectBilling answers what one billed object (a run, a flow, an endpoint) cost.
func (s *BillingService) SubjectBilling(ctx context.Context, kind, subjectID string, opts ...RequestOption) (*SubjectBillingView, error) {
	return s.client.Raw.GetOrganizationSubjectBilling(ctx, GetOrganizationSubjectBillingParams{Kind: kind, SubjectID: subjectID}, opts...)
}

// RecentPayments answers the recent payments.
func (s *BillingService) RecentPayments(ctx context.Context, opts ...RequestOption) (*RecentPaymentsView, error) {
	return s.client.Raw.ListOrganizationRecentPayments(ctx, ListOrganizationRecentPaymentsParams{}, opts...)
}

// Plans answers the plans on offer.
func (s *BillingService) Plans(ctx context.Context, opts ...RequestOption) (*PlansView, error) {
	return s.client.Raw.ListBillingPlans(ctx, opts...)
}

// PlanGpuPrices answers the card prices each plan sets.
func (s *BillingService) PlanGpuPrices(ctx context.Context, opts ...RequestOption) (*PlanGpuPricesView, error) {
	return s.client.Raw.GetBillingPlanGpuPrices(ctx, GetBillingPlanGpuPricesParams{}, opts...)
}

// Plan answers the organization's plan.
func (s *BillingService) Plan(ctx context.Context, opts ...RequestOption) (*CurrentPlanView, error) {
	return s.client.Raw.GetOrganizationPlan(ctx, opts...)
}

// Search searches the billing entries.
func (s *BillingService) Search(ctx context.Context, params SearchBillingParams, opts ...RequestOption) (*BillingServiceSearchResults, error) {
	return s.client.Raw.SearchBilling(ctx, params, opts...)
}

// Get answers a payment's receipt, by its number.
func (s *BillingReceiptsService) Get(ctx context.Context, number int64, opts ...RequestOption) (*PaymentReceiptView, error) {
	return s.client.Raw.GetOrganizationPaymentReceipt(ctx, GetOrganizationPaymentReceiptParams{Number: number}, opts...)
}

// PDF answers a payment's receipt as a PDF file; asCopy marks it a copy. The caller closes it.
func (s *BillingReceiptsService) PDF(ctx context.Context, number int64, asCopy bool, opts ...RequestOption) (io.ReadCloser, error) {
	var file io.ReadCloser
	err := s.client.do(ctx, "DownloadOrganizationPaymentReceiptPdf", &RequestArgs{Path: map[string]any{"number": number}, Query: copyQuery(asCopy)}, &file, fileAnswer(opts))
	return file, err
}

// Mail mails a payment's receipt again, to the address to (the account's address when empty).
func (s *BillingReceiptsService) Mail(ctx context.Context, number int64, to string, opts ...RequestOption) (*ReceiptMailView, error) {
	return s.client.Raw.SendOrganizationPaymentReceiptMail(ctx, SendOrganizationPaymentReceiptMailParams{Number: number, Body: &SendReceiptMailRequest{To: optionalText(to)}}, opts...)
}

// PlanPayments answers the plan payments, newest first: Limit of them, Before a payment number to read the page after
// it (params nil: the first page at the API's size).
func (s *BillingReceiptsService) PlanPayments(ctx context.Context, params *ListOrganizationPlanPaymentsParams, opts ...RequestOption) (*PlanPaymentsView, error) {
	var p ListOrganizationPlanPaymentsParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.ListOrganizationPlanPayments(ctx, p, opts...)
}

// PlanPayment answers one plan payment, by its number.
func (s *BillingReceiptsService) PlanPayment(ctx context.Context, number int64, opts ...RequestOption) (*PaymentDetailView, error) {
	return s.client.Raw.GetOrganizationPlanPayment(ctx, GetOrganizationPlanPaymentParams{Number: number}, opts...)
}

// PlanPDF answers a plan payment's receipt as a PDF file; asCopy marks it a copy. The caller closes it.
func (s *BillingReceiptsService) PlanPDF(ctx context.Context, number int64, asCopy bool, opts ...RequestOption) (io.ReadCloser, error) {
	var file io.ReadCloser
	err := s.client.do(ctx, "DownloadOrganizationPlanReceiptPdf", &RequestArgs{Path: map[string]any{"number": number}, Query: copyQuery(asCopy)}, &file, fileAnswer(opts))
	return file, err
}

// PlanMail mails a plan payment's receipt again, to the address to (the account's address when empty).
func (s *BillingReceiptsService) PlanMail(ctx context.Context, number int64, to string, opts ...RequestOption) (*ReceiptMailView, error) {
	return s.client.Raw.SendOrganizationPlanReceiptMail(ctx, SendOrganizationPlanReceiptMailParams{Number: number, Body: &SendReceiptMailRequest{To: optionalText(to)}}, opts...)
}

// Get answers the subscription.
func (s *BillingSubscriptionService) Get(ctx context.Context, opts ...RequestOption) (*OrganizationSubscriptionView, error) {
	return s.client.Raw.GetOrganizationSubscription(ctx, opts...)
}

// PreviewChange answers what a change to another plan or cycle would cost now, without changing anything.
func (s *BillingSubscriptionService) PreviewChange(ctx context.Context, params PreviewOrganizationPlanChangeParams, opts ...RequestOption) (*PlanChangePreviewView, error) {
	return s.client.Raw.PreviewOrganizationPlanChange(ctx, params, opts...)
}

// Subscribe spends money (owner-only billing:pay): it subscribes to Plan for Cycle, both required.
func (s *BillingSubscriptionService) Subscribe(ctx context.Context, body SubscribeRequest, opts ...RequestOption) (*SubscriptionView, error) {
	if err := requireFields("SubscribeOrganizationToPlan", []string{"plan", "cycle"}, givenText(body.Plan), givenText(body.Cycle)); err != nil {
		return nil, err
	}
	return s.client.Raw.SubscribeOrganizationToPlan(ctx, SubscribeOrganizationToPlanParams{Body: &body}, opts...)
}

// Change spends money (owner-only billing:pay): it changes the plan to Plan for Cycle; ShownDueUsd is the amount the
// caller showed and accepts. All three are required.
func (s *BillingSubscriptionService) Change(ctx context.Context, body ChangePlanRequest, opts ...RequestOption) (*SubscriptionView, error) {
	if err := requireFields("ChangeOrganizationPlan", []string{"plan", "cycle", "shownDueUsd"},
		givenText(body.Plan), givenText(body.Cycle), body.ShownDueUsd != nil); err != nil {
		return nil, err
	}
	return s.client.Raw.ChangeOrganizationPlan(ctx, ChangeOrganizationPlanParams{Body: &body}, opts...)
}

// KeepCurrent commits money (owner-only billing:pay): it drops a change of plan waiting for the next cycle and keeps
// the current plan.
func (s *BillingSubscriptionService) KeepCurrent(ctx context.Context, opts ...RequestOption) (*SubscriptionView, error) {
	return s.client.Raw.KeepOrganizationCurrentPlan(ctx, KeepOrganizationCurrentPlanParams{}, opts...)
}

// Cancel commits money (owner-only billing:pay): it cancels the subscription.
func (s *BillingSubscriptionService) Cancel(ctx context.Context, opts ...RequestOption) (*SubscriptionView, error) {
	return s.client.Raw.CancelOrganizationSubscription(ctx, CancelOrganizationSubscriptionParams{}, opts...)
}

// Resume commits money (owner-only billing:pay): it resumes a canceled subscription before it ends.
func (s *BillingSubscriptionService) Resume(ctx context.Context, opts ...RequestOption) (*SubscriptionView, error) {
	return s.client.Raw.ResumeOrganizationSubscription(ctx, ResumeOrganizationSubscriptionParams{}, opts...)
}

// OpenCardPage answers the hosted page where a person enters a card (owner-only billing:pay); a program never takes
// card fields. body may be nil.
func (s *BillingSubscriptionService) OpenCardPage(ctx context.Context, body *OpenSubscriptionCardRequest, opts ...RequestOption) (*SubscriptionCardView, error) {
	return s.client.Raw.OpenOrganizationSubscriptionCard(ctx, OpenOrganizationSubscriptionCardParams{Body: body}, opts...)
}

// Get answers the storage the organization uses.
func (s *BillingStorageService) Get(ctx context.Context, opts ...RequestOption) (*StorageUsageView, error) {
	return s.client.Raw.GetOrganizationStorage(ctx, opts...)
}

// History answers the storage used day by day over the last days (the API's default when params or its Days is nil).
func (s *BillingStorageService) History(ctx context.Context, params *GetOrganizationStorageHistoryParams, opts ...RequestOption) (*StorageHistoryView, error) {
	var p GetOrganizationStorageHistoryParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.GetOrganizationStorageHistory(ctx, p, opts...)
}

// Measure measures the storage now and answers the measurement.
func (s *BillingStorageService) Measure(ctx context.Context, opts ...RequestOption) (*StorageMeasurementView, error) {
	return s.client.Raw.MeasureOrganizationStorage(ctx, opts...)
}

// Packs answers the storage packs on offer and the ones held.
func (s *BillingStorageService) Packs(ctx context.Context, opts ...RequestOption) (*StoragePacksView, error) {
	return s.client.Raw.ListOrganizationStoragePacks(ctx, opts...)
}

// SetPack spends money (owner-only billing:pay): it sets a storage pack's Quantity for Cycle; ShownDueUsd is the
// amount accepted. All three are required.
func (s *BillingStorageService) SetPack(ctx context.Context, pack string, body SetStoragePackRequest, opts ...RequestOption) (*StoragePackLineView, error) {
	if err := requireFields("SetOrganizationStoragePack", []string{"quantity", "cycle", "shownDueUsd"},
		body.Quantity != nil, givenText(body.Cycle), body.ShownDueUsd != nil); err != nil {
		return nil, err
	}
	return s.client.Raw.SetOrganizationStoragePack(ctx, SetOrganizationStoragePackParams{Pack: pack, Body: &body}, opts...)
}

// Terms answers the terms of a top-up: the currencies, the least and the most, the fee.
func (s *BillingTopUpsService) Terms(ctx context.Context, opts ...RequestOption) (*TopUpTermsView, error) {
	return s.client.Raw.GetOrganizationTopUpTerms(ctx, opts...)
}

// List answers the top-ups, newest first, as a pager: All(ctx) is every top-up as the loop reads it,
// Page(ctx, cursor) one page. params sets the page size (Limit) and where the reading starts (Before; nil: the newest).
func (s *BillingTopUpsService) List(params *ListOrganizationTopUpsParams, opts ...RequestOption) *Pager[TopUpView, string] {
	var p ListOrganizationTopUpsParams
	if params != nil {
		p = *params
	}
	return NewPager(func(ctx context.Context, before *string) (Page[TopUpView, string], error) {
		page := p
		if before != nil {
			page.Before = before
		}
		answer, err := s.client.Raw.ListOrganizationTopUps(ctx, page, opts...)
		if err != nil || answer == nil {
			return Page[TopUpView, string]{}, err
		}
		result := Page[TopUpView, string]{Items: answer.TopUps}
		if answer.NextBefore != "" {
			next := answer.NextBefore
			result.Next = &next
		}
		return result, nil
	}, p.Before)
}

// Get answers one top-up.
func (s *BillingTopUpsService) Get(ctx context.Context, id string, opts ...RequestOption) (*TopUpView, error) {
	return s.client.Raw.GetOrganizationTopUp(ctx, GetOrganizationTopUpParams{IntentID: id}, opts...)
}

// Start spends money (owner-only billing:pay): it starts a top-up of Amount (required) and answers it with its
// CheckoutURL, the hosted page where a person pays. It carries an idempotency key, so a retry never starts a second
// one.
func (s *BillingTopUpsService) Start(ctx context.Context, body StartTopUpRequest, opts ...RequestOption) (*TopUpView, error) {
	if err := requireFields("StartOrganizationTopUp", []string{"amount"}, body.Amount != nil); err != nil {
		return nil, err
	}
	return s.client.Raw.StartOrganizationTopUp(ctx, StartOrganizationTopUpParams{Body: &body}, opts...)
}

// WaitFor waits until a top-up is paid (Succeeded) and answers it; it answers an *UnexpectedStatusError carrying the
// top-up when it failed, expired or was canceled. The deadline is the context's; ending the wait leaves the top-up
// as it is.
func (s *BillingTopUpsService) WaitFor(ctx context.Context, id string, options *TopUpWaitOptions) (*TopUpView, error) {
	spec := WaitSpec[*TopUpView]{
		Read: func(ctx context.Context) (*TopUpView, error) {
			return s.client.Raw.GetOrganizationTopUp(ctx, GetOrganizationTopUpParams{IntentID: id})
		},
		Done: func(topUp *TopUpView) bool { return topUp != nil && topUp.Status == PaymentIntentStatusSucceeded },
		Ended: func(topUp *TopUpView) bool {
			return topUp != nil && topUp.Status != PaymentIntentStatusCreated && topUp.Status != PaymentIntentStatusPending
		},
		Status: func(topUp *TopUpView) string {
			if topUp == nil {
				return ""
			}
			return string(topUp.Status)
		},
		Describe: "top-up " + id,
	}
	if options != nil {
		spec.OnUpdate = options.OnUpdate
		spec.PollInterval = options.PollInterval
		spec.MaxPollInterval = options.MaxPollInterval
	}
	return WaitFor(ctx, spec)
}

// Get answers the automatic top-up's settings.
func (s *BillingAutoTopUpService) Get(ctx context.Context, opts ...RequestOption) (*AutoTopUpView, error) {
	return s.client.Raw.GetOrganizationAutoTopUp(ctx, opts...)
}

// Set spends money (owner-only billing:pay): when the balance falls under ThresholdUsd, the card on file is charged
// AmountUsd. Enabled, ThresholdUsd and AmountUsd are required.
func (s *BillingAutoTopUpService) Set(ctx context.Context, body SaveAutoTopUpRequest, opts ...RequestOption) (*AutoTopUpView, error) {
	if err := requireFields("SaveOrganizationAutoTopUp", []string{"enabled", "thresholdUsd", "amountUsd"},
		body.Enabled != nil, body.ThresholdUsd != nil, body.AmountUsd != nil); err != nil {
		return nil, err
	}
	return s.client.Raw.SaveOrganizationAutoTopUp(ctx, SaveOrganizationAutoTopUpParams{Body: &body}, opts...)
}

// Get answers the billing settings.
func (s *BillingSettingsService) Get(ctx context.Context, opts ...RequestOption) (*BillingSettingsView, error) {
	return s.client.Raw.GetOrganizationBillingSettings(ctx, opts...)
}

// Set changes the billing settings (owner-only billing:pay).
func (s *BillingSettingsService) Set(ctx context.Context, body SaveBillingSettingsRequest, opts ...RequestOption) (*BillingSettingsView, error) {
	return s.client.Raw.SaveOrganizationBillingSettings(ctx, SaveOrganizationBillingSettingsParams{Body: &body}, opts...)
}

// Profile answers the billing profile.
func (s *BillingSettingsService) Profile(ctx context.Context, opts ...RequestOption) (*BillingProfileView, error) {
	return s.client.Raw.GetOrganizationBillingProfile(ctx, opts...)
}

// SetProfile writes the whole billing profile (owner-only billing:pay).
func (s *BillingSettingsService) SetProfile(ctx context.Context, body SaveBillingProfileRequest, opts ...RequestOption) (*BillingProfileView, error) {
	return s.client.Raw.SaveOrganizationBillingProfile(ctx, SaveOrganizationBillingProfileParams{Body: &body}, opts...)
}

// SetProfileField changes one field of the billing profile (owner-only billing:pay).
func (s *BillingSettingsService) SetProfileField(ctx context.Context, body SaveBillingProfileFieldRequest, opts ...RequestOption) (*BillingProfileView, error) {
	return s.client.Raw.SaveOrganizationBillingProfileField(ctx, SaveOrganizationBillingProfileFieldParams{Body: &body}, opts...)
}

// List answers the billing notices, at most limit of them (the API's default when 0).
func (s *BillingNoticesService) List(ctx context.Context, limit int, opts ...RequestOption) (*BillingNoticesView, error) {
	var params GetOrganizationBillingNoticesParams
	if limit > 0 {
		params.Limit = &limit
	}
	return s.client.Raw.GetOrganizationBillingNotices(ctx, params, opts...)
}

// Mark marks one billing notice read or unread.
func (s *BillingNoticesService) Mark(ctx context.Context, noticeID string, read bool, opts ...RequestOption) error {
	return s.client.Raw.MarkOrganizationBillingNotice(ctx, MarkOrganizationBillingNoticeParams{NoticeID: noticeID, Read: readOrUnread(read)}, opts...)
}

// MarkAllRead marks every billing notice read.
func (s *BillingNoticesService) MarkAllRead(ctx context.Context, opts ...RequestOption) error {
	return s.client.Raw.MarkAllOrganizationBillingNoticesRead(ctx, opts...)
}

// Catalog answers the public card catalogue, which needs no key; secureHostsOnly keeps only the cards on secure
// hosts.
func (s *BillingPublicService) Catalog(ctx context.Context, secureHostsOnly bool, opts ...RequestOption) (json.RawMessage, error) {
	var params GetPublicCatalogParams
	if secureHostsOnly {
		params.SecureHostsOnly = &secureHostsOnly
	}
	return s.client.Raw.GetPublicCatalog(ctx, params, opts...)
}

// Pricing answers the public pricing, which needs no key.
func (s *BillingPublicService) Pricing(ctx context.Context, opts ...RequestOption) (*PublicPricingView, error) {
	return s.client.Raw.GetPublicPricing(ctx, opts...)
}

// copyQuery answers the query of a receipt's PDF: copy=true when it is a copy, nothing otherwise.
func copyQuery(asCopy bool) map[string]any {
	if !asCopy {
		return nil
	}
	return map[string]any{"copy": true}
}

// optionalText answers a text field of a request: nil (left out) when empty.
func optionalText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
