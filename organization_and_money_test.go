package sigvard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// The Go form of the TypeScript SDK's test/organizationAndMoney.test.ts (roadmap item F50.8).

func topUpAnswer(id, status string) map[string]any {
	return map[string]any{"id": id, "status": status, "amount": 50, "fee": 0, "charge": 50, "currency": "USD",
		"checkoutUrl": "https://pay/" + id, "expiresAt": nil, "failure": nil, "createdAt": "", "updatedAt": "", "receipt": nil}
}

func fileAnswerOf(contentType, text string) fakeAnswer {
	return func(w http.ResponseWriter, _ fakeCall) {
		w.Header().Set("Content-Type", contentType)
		_, _ = io.WriteString(w, text)
	}
}

func mustJSONBody(t *testing.T, call fakeCall, want string) {
	t.Helper()
	var got, expected any
	if err := json.Unmarshal(call.body, &got); err != nil {
		t.Fatalf("body %q: %v", call.body, err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("body %s, want %s", call.body, want)
	}
}

func mustQuery(t *testing.T, call fakeCall, want string) {
	t.Helper()
	got, _ := url.ParseQuery(call.query)
	expected, _ := url.ParseQuery(want)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("%s query %q, want %q", call.path, call.query, want)
	}
}

func lastCall(api *fakeAPI) fakeCall {
	calls := api.allCalls()
	return calls[len(calls)-1]
}

func TestBillingStartsATopUpWithTheAmountAndAnIdempotencyKey(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"POST /api/billing/top-ups":   {okAnswer(topUpAnswer("t1", "Created"))},
	})
	client := newTestClient(t, api)
	started, err := client.Billing.TopUps.Start(context.Background(), StartTopUpRequest{Amount: Ptr(50.0)}, WithIdempotencyKey("k-1"))
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, started.CheckoutURL, "https://pay/t1", "checkout page")
	call := lastCall(api)
	mustJSONBody(t, call, `{"amount":50}`)
	mustEqual(t, call.header.Get("Idempotency-Key"), "k-1", "idempotency key")
}

func TestBillingRefusesACallThatSpendsMoneyWithoutItsAmountBeforeAnythingIsSent(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{})
	client := newTestClient(t, api)
	ctx := context.Background()
	var invalid *InvalidRequestError
	if _, err := client.Billing.TopUps.Start(ctx, StartTopUpRequest{}); !errors.As(err, &invalid) {
		t.Fatalf("top-up without an amount: %T %v", err, err)
	}
	if _, err := client.Billing.Subscription.Change(ctx, ChangePlanRequest{Plan: Ptr("pro"), Cycle: Ptr("monthly")}); err == nil || !strings.Contains(err.Error(), "shownDueUsd") {
		t.Fatalf("change without the amount shown: %v", err)
	}
	if _, err := client.Billing.AutoTopUp.Set(ctx, SaveAutoTopUpRequest{Enabled: Ptr(true), ThresholdUsd: Ptr(5.0)}); err == nil || !strings.Contains(err.Error(), "amountUsd") {
		t.Fatalf("automatic top-up without the amount: %v", err)
	}
	if _, err := client.Billing.Subscription.Subscribe(ctx, SubscribeRequest{Plan: Ptr("")}); err == nil || !strings.Contains(err.Error(), "plan, cycle") {
		t.Fatalf("subscribe without a plan: %v", err)
	}
	if _, err := client.Billing.Storage.SetPack(ctx, "1tb", SetStoragePackRequest{Quantity: Ptr(1)}); err == nil || !strings.Contains(err.Error(), "cycle, shownDueUsd") {
		t.Fatalf("storage pack without the cycle and amount: %v", err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestBillingWaitsForATopUpToBePaidAndFailsWhenItExpired(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/billing/top-ups/t1": {okAnswer(topUpAnswer("t1", "Pending")), okAnswer(topUpAnswer("t1", "Succeeded"))},
		"GET /api/billing/top-ups/t2": {okAnswer(topUpAnswer("t2", "Expired"))},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	var seen []PaymentIntentStatus
	options := &TopUpWaitOptions{OnUpdate: func(topUp *TopUpView) { seen = append(seen, topUp.Status) }, PollInterval: 1, MaxPollInterval: 1}
	paid, err := client.Billing.TopUps.WaitFor(ctx, "t1", options)
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, paid.Status, PaymentIntentStatusSucceeded, "status")
	mustEqual(t, len(seen), 2, "states seen")
	_, err = client.Billing.TopUps.WaitFor(ctx, "t2", nil)
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expired top-up: %T %v", err, err)
	}
	mustEqual(t, unexpected.ObjectStatus, "Expired", "status of the error")
}

func TestBillingWalksTheLedgerPageByPage(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/billing/ledger": {func(w http.ResponseWriter, call fakeCall) {
			if strings.Contains(call.query, "before=7") {
				okAnswer(map[string]any{"entries": []any{map[string]any{"sequence": 7}}, "nextBefore": nil})(w, call)
				return
			}
			okAnswer(map[string]any{"entries": []any{map[string]any{"sequence": 9}, map[string]any{"sequence": 8}}, "nextBefore": 7})(w, call)
		}},
	})
	client := newTestClient(t, api)
	entries, err := Collect(client.Billing.Ledger(&ListOrganizationBillingLedgerParams{Limit: Ptr(2)}).All(context.Background()), 0)
	if err != nil {
		t.Fatal(err)
	}
	var sequences []int
	for _, entry := range entries {
		sequences = append(sequences, entry.Sequence)
	}
	if !reflect.DeepEqual(sequences, []int{9, 8, 7}) {
		t.Fatalf("sequences %v", sequences)
	}
	mustQuery(t, lastCall(api), "limit=2&before=7")
}

func TestBillingWalksTheActivityAndTheTopUpsByTheirCursors(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/billing/activity": {func(w http.ResponseWriter, call fakeCall) {
			if strings.Contains(call.query, "after=c2") {
				okAnswer(map[string]any{"entries": []any{map[string]any{"id": "e3"}}, "next": nil})(w, call)
				return
			}
			okAnswer(map[string]any{"entries": []any{map[string]any{"id": "e1"}, map[string]any{"id": "e2"}}, "next": "c2"})(w, call)
		}},
		"GET /api/billing/top-ups": {func(w http.ResponseWriter, call fakeCall) {
			if strings.Contains(call.query, "before=t2") {
				okAnswer(map[string]any{"topUps": []any{}, "nextBefore": ""})(w, call)
				return
			}
			okAnswer(map[string]any{"topUps": []any{topUpAnswer("t3", "Succeeded"), topUpAnswer("t2", "Expired")}, "nextBefore": "t2"})(w, call)
		}},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	entries, err := Collect(client.Billing.Activity(&ListOrganizationActivityParams{Q: Ptr("run")}).All(ctx), 0)
	if err != nil {
		t.Fatal(err)
	}
	mustLen(t, entries, 3, "activity entries")
	mustQuery(t, api.callsTo("/billing/activity")[1], "q=run&after=c2")
	topUps, err := Collect(client.Billing.TopUps.List(nil).All(ctx), 0)
	if err != nil {
		t.Fatal(err)
	}
	mustLen(t, topUps, 2, "top-ups")
	mustQuery(t, lastCall(api), "before=t2")
	page, err := client.Billing.TopUps.List(&ListOrganizationTopUpsParams{Limit: Ptr(2)}).Page(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Next == nil || *page.Next != "t2" {
		t.Fatalf("page %+v", page)
	}
	mustQuery(t, lastCall(api), "limit=2")
	second, err := client.Billing.TopUps.List(&ListOrganizationTopUpsParams{Limit: Ptr(2)}).Page(ctx, page.Next)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 0 || second.Next != nil {
		t.Fatalf("second page %+v", second)
	}
	mustQuery(t, lastCall(api), "limit=2&before=t2")
}

func TestBillingReadsAStatementAsAFile(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange":              {exchangeAnswer("org-1", 60)},
		"GET /api/billing/statements/2026-11/csv":  {fileAnswerOf("text/csv", "a,b\n1,2")},
		"GET /api/billing/activity/export/csv":     {fileAnswerOf("text/csv", "x")},
		"GET /api/billing/history.csv":             {fileAnswerOf("text/csv", "h")},
		"GET /api/billing/receipts/12/pdf":         {fileAnswerOf("application/pdf", "%PDF")},
		"GET /api/billing/plan-receipts/7/pdf":     {fileAnswerOf("application/pdf", "%PDF")},
		"GET /api/billing/statements/2026-11/html": {fileAnswerOf("text/html", "<p>")},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	file, err := client.Billing.StatementFile(ctx, "2026-11", "csv")
	if err != nil {
		t.Fatal(err)
	}
	text, _ := io.ReadAll(file)
	file.Close()
	mustEqual(t, string(text), "a,b\n1,2", "statement")

	exported, err := client.Billing.ExportActivity(ctx, "csv", &ExportOrganizationActivityParams{From: Ptr("2026-11-01")})
	if err != nil {
		t.Fatal(err)
	}
	exported.Close()
	mustQuery(t, lastCall(api), "from=2026-11-01")
	history, err := client.Billing.History(ctx)
	if err != nil {
		t.Fatal(err)
	}
	history.Close()
	for _, read := range []func() (io.ReadCloser, error){
		func() (io.ReadCloser, error) { return client.Billing.Receipts.PDF(ctx, 12, false) },
		func() (io.ReadCloser, error) { return client.Billing.Receipts.PlanPDF(ctx, 7, false) },
	} {
		pdf, err := read()
		if err != nil {
			t.Fatal(err)
		}
		head, _ := io.ReadAll(pdf)
		pdf.Close()
		mustEqual(t, string(head), "%PDF", "receipt")
		mustEqual(t, lastCall(api).query, "", "query of a receipt that is no copy")
	}
}

func TestBillingPassesTheReadsQuery(t *testing.T) {
	ledgerEntry := "0b5a9c1e-2d3f-4a6b-8c7d-9e0f1a2b3c4d"
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange":            {exchangeAnswer("org-1", 60)},
		"GET /api/billing":                       {okAnswer(map[string]any{"balance": map[string]any{}})},
		"GET /api/billing/storage/history":       {okAnswer(map[string]any{"points": []any{}})},
		"GET /api/billing/plan-payments":         {okAnswer(map[string]any{"payments": []any{}})},
		"GET /api/billing/receipts/12/pdf":       {fileAnswerOf("application/pdf", "%PDF")},
		"GET /api/billing/plan-receipts/7/pdf":   {fileAnswerOf("application/pdf", "%PDF")},
		"GET /api/billing/public/gpus":           {okAnswer([]any{})},
		"GET /api/billing/ledger/" + ledgerEntry: {okAnswer(map[string]any{"id": ledgerEntry})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	steps := []func() error{
		func() error {
			_, err := client.Billing.Balance(ctx, &GetOrganizationBillingParams{Months: Ptr(12)})
			return err
		},
		func() error {
			_, err := client.Billing.Storage.History(ctx, &GetOrganizationStorageHistoryParams{Days: Ptr(366)})
			return err
		},
		func() error {
			_, err := client.Billing.Receipts.PlanPayments(ctx, &ListOrganizationPlanPaymentsParams{Limit: Ptr(10), Before: Ptr(int64(40))})
			return err
		},
		func() error { file, err := client.Billing.Receipts.PDF(ctx, 12, true); closeFile(file); return err },
		func() error { file, err := client.Billing.Receipts.PlanPDF(ctx, 7, true); closeFile(file); return err },
		func() error { _, err := client.Billing.Public.Catalog(ctx, true); return err },
		func() error { _, err := client.Billing.LedgerEntry(ctx, ledgerEntry); return err },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	for _, call := range api.allCalls()[1:] {
		address := strings.TrimPrefix(call.path, "/api")
		if call.query != "" {
			address += "?" + call.query
		}
		got = append(got, address)
	}
	want := []string{
		"/billing?months=12",
		"/billing/storage/history?days=366",
		"/billing/plan-payments?before=40&limit=10",
		"/billing/receipts/12/pdf?copy=true",
		"/billing/plan-receipts/7/pdf?copy=true",
		"/billing/public/gpus?secureHostsOnly=true",
		"/billing/ledger/" + ledgerEntry,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("calls\n%v\nwant\n%v", got, want)
	}
}

func closeFile(file io.ReadCloser) {
	if file != nil {
		file.Close()
	}
}

func TestOrganizationAnswersThePersonsNotificationSettingsAndPushTyped(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/organization/settings/notifications": {okAnswer(map[string]any{"email": "a@b.c", "emailAvailable": true,
			"emailNote": nil, "emailKinds": []string{"run.failed"}, "kinds": []any{}, "pushKinds": []any{}, "pushChoices": []any{}})},
		"POST /api/organization/settings/notifications/test": {okAnswer(map[string]any{"sentTo": "a@b.c"})},
		"GET /api/organization/settings/push":                {okAnswer(map[string]any{"available": true, "publicKey": "k", "browsers": 2})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	settings, err := client.Organization.Settings.Notifications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(settings.EmailKinds, []string{"run.failed"}) || !settings.EmailAvailable {
		t.Fatalf("settings %+v", settings)
	}
	sent, err := client.Organization.Settings.TestEmail(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, sent.SentTo, "a@b.c", "sent to")
	push, err := client.Organization.Settings.BrowserPush(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, push.Browsers, 2, "browsers")
}

func TestBillingMailsAReceiptAgainToTheAddressGiven(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange":            {exchangeAnswer("org-1", 60)},
		"POST /api/billing/receipts/12/mail":     {okAnswer(map[string]any{"sentTo": "a@b.c"})},
		"POST /api/billing/plan-receipts/7/mail": {okAnswer(map[string]any{"sentTo": "o@b.c"})},
	})
	client := newTestClient(t, api)
	if _, err := client.Billing.Receipts.Mail(context.Background(), 12, "a@b.c"); err != nil {
		t.Fatal(err)
	}
	mustJSONBody(t, lastCall(api), `{"to":"a@b.c"}`)
	if _, err := client.Billing.Receipts.PlanMail(context.Background(), 7, ""); err != nil {
		t.Fatal(err)
	}
	mustJSONBody(t, lastCall(api), `{}`)
}

func TestOrganizationNamesTheKeysOwnOrganizationWhenNoneIsGiven(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange":             {exchangeAnswer("org-1", 60)},
		"GET /api/auth/pat/organization/org-1":    {okAnswer([]any{})},
		"GET /api/organization/org-2":             {okAnswer(map[string]any{"id": "org-2"})},
		"GET /api/organization/org-1/invitations": {okAnswer([]any{})},
		"DELETE /api/workers/org-1/u1":            {okAnswer(nil)},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	if _, err := client.Tokens.List(ctx, ""); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, lastCall(api).path, "/api/auth/pat/organization/org-1", "keys of the own organization")
	if _, err := client.Organization.Get(ctx, "org-2"); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, lastCall(api).path, "/api/organization/org-2", "the organization named")
	if _, err := client.Organization.Invitations.List(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if err := client.Organization.Members.Remove(ctx, "u1", ""); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, lastCall(api).path, "/api/workers/org-1/u1", "member of the own organization")
	mustLen(t, api.callsTo("/exchange"), 1, "exchanges")
}

func TestOrganizationAsksForTheOrganizationWhenTheTokenNamesNone(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{})
	client, err := NewClient(WithAccessToken(fakeJWT(map[string]any{"perm": []string{"org:read"}})), WithBaseURL(api.baseURL()))
	if err != nil {
		t.Fatal(err)
	}
	var invalid *InvalidRequestError
	if _, err := client.Organization.Get(context.Background(), ""); !errors.As(err, &invalid) {
		t.Fatalf("got %T %v", err, err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestTokensCreatesAKeyInTheKeysOwnOrganizationUnlessAnotherIsNamed(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"POST /api/auth/pat":          {okAnswer(map[string]any{"token": "sgvpat_new", "details": map[string]any{}})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	created, err := client.Tokens.Create(ctx, CreateTokenParams{Name: "ci", Scopes: []string{"runs:read"}, LifetimeDays: Ptr(30)})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, created.Token, "sgvpat_new", "the secret, answered once")
	mustJSONBody(t, lastCall(api), `{"name":"ci","scopes":["runs:read"],"lifetimeDays":30,"organizationId":"org-1"}`)
	if _, err := client.Tokens.Create(ctx, CreateTokenParams{Name: "other", OrganizationID: "org-2"}); err != nil {
		t.Fatal(err)
	}
	mustJSONBody(t, lastCall(api), `{"name":"other","organizationId":"org-2"}`)
}

func TestTokensReadTheUsageOfTheOwnOrganization(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange":                      {exchangeAnswer("org-1", 60)},
		"GET /api/auth/pat/organization/org-1/usage":       {okAnswer(map[string]any{})},
		"POST /api/auth/pat/organization/org-1/revoke-all": {okAnswer(map[string]any{})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	if _, err := client.Tokens.Usage(ctx, &GetOrganizationPersonalAccessTokenUsageParams{Days: Ptr(7)}); err != nil {
		t.Fatal(err)
	}
	mustQuery(t, lastCall(api), "days=7")
	if _, err := client.Tokens.RevokeAll(ctx, ""); err != nil {
		t.Fatal(err)
	}
}

func TestNoticesMarkANoticeReadOrUnreadByItsPath(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange":                   {exchangeAnswer("org-1", 60)},
		"POST /api/runs/organization/notices/n1/unread": {okAnswer(nil)},
		"POST /api/runs/r1/notifications/k1/read":       {okAnswer(nil)},
		"POST /api/runs/r1/notifications/k2/unread":     {okAnswer(nil)},
		"POST /api/billing/notices/b1/read":             {okAnswer(nil)},
	})
	client := newTestClient(t, api)
	ctx := context.Background()
	for _, mark := range []func() error{
		func() error { return client.Notices.Mark(ctx, "n1", false) },
		func() error { return client.Notices.Run.Mark(ctx, "r1", "k1", true) },
		func() error { return client.Notices.Run.Mark(ctx, "r1", "k2", false) },
		func() error { return client.Billing.Notices.Mark(ctx, "b1", true) },
	} {
		if err := mark(); err != nil {
			t.Fatal(err)
		}
	}
	var paths []string
	for _, call := range api.allCalls()[1:] {
		paths = append(paths, call.path)
	}
	want := []string{"/api/runs/organization/notices/n1/unread", "/api/runs/r1/notifications/k1/read",
		"/api/runs/r1/notifications/k2/unread", "/api/billing/notices/b1/read"}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths %v", paths)
	}
}

func TestSearchSendsTheTextAndItsFilters(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/search":             {okAnswer(map[string]any{"hits": []any{}})},
	})
	client := newTestClient(t, api)
	if _, err := client.Search.Query(context.Background(), "llama", &SearchParams{ObjectType: Ptr("run")}); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, lastCall(api).query, "objectType=run&q=llama", "query")
}
