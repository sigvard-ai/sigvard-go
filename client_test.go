package sigvard

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sigvard-ai/sigvard-go/internal/useragent"
)

const testKey = "sgvpat_abc_secret"

func newTestClient(t *testing.T, api *fakeAPI, opts ...Option) *Client {
	t.Helper()
	client, err := NewClient(append([]Option{WithAPIKey(testKey), WithBaseURL(api.baseURL())}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestClientExchangesTheKeyOnceAndAnswersTheData(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/runs/r1":            {okAnswer(map[string]any{"id": "r1", "status": "running"})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()

	var wg sync.WaitGroup
	answers := make([]*RunDetailView, 2)
	errs := make([]error, 2)
	for i := range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			answers[i], errs[i] = client.Raw.GetRun(ctx, GetRunParams{ID: "r1"})
		}()
	}
	wg.Wait()

	for i := range 2 {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		mustEqual(t, string(answers[i].ID), "r1", "id")
	}
	exchanges := api.callsTo("/auth/pat/exchange")
	mustLen(t, exchanges, 1, "exchanges")
	mustEqual(t, exchanges[0].header.Get("Authorization"), "Bearer "+testKey, "exchange authorization")
	reads := api.callsTo("/runs/r1")
	for _, read := range reads {
		if !strings.HasPrefix(read.header.Get("Authorization"), "Bearer ey") {
			t.Fatalf("a read carries %q", read.header.Get("Authorization"))
		}
		if strings.Contains(read.header.Get("Authorization"), "secret") {
			t.Fatal("the key went to a read")
		}
	}
	mustEqual(t, reads[0].header.Get("X-Sigvard-Client"), "sigvard-go/"+Version, "X-Sigvard-Client")
	mustEqual(t, reads[0].header.Get("User-Agent"), useragent.Build(Version), "User-Agent")
	mustEqual(t, reads[0].path, "/api/runs/r1", "path")
	mustEqual(t, client.OrganizationID(), "org-1", "organization")
}

func TestClientSendsTheProgramsOwnUserAgentWhateverItsLetterCase(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/runs/r1":            {okAnswer(map[string]any{"id": "r1"})},
	})
	client := newTestClient(t, api, WithHeader("user-agent", "my-app/1.0"))
	if _, err := client.Raw.GetRun(context.Background(), GetRunParams{ID: "r1"}); err != nil {
		t.Fatal(err)
	}
	read := api.callsTo("/runs/r1")[0]
	mustEqual(t, strings.Join(read.header.Values("User-Agent"), ", "), "my-app/1.0", "User-Agent")
	mustEqual(t, read.header.Get("X-Sigvard-Client"), "sigvard-go/"+Version, "X-Sigvard-Client")
}

func TestClientBuildsTheQueryAndLeavesOutWhatIsNotGiven(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange":        {exchangeAnswer("org-1", 60)},
		"GET /api/datasets/uploads/d1/parts": {okAnswer(map[string]any{"parts": []any{}})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()

	if _, err := client.Raw.ListDatasetUploadParts(ctx, ListDatasetUploadPartsParams{ID: "d1", Bytes: 10, PartBytes: 5}); err != nil {
		t.Fatal(err)
	}
	err := client.Request(ctx, "ListDatasetUploadParts", &RequestArgs{
		Path:  map[string]any{"id": "d1"},
		Query: map[string]any{"Bytes": 10, "PartBytes": 5, "FileName": nil, "Tags": []string{"x", "y"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := api.callsTo("/parts")
	mustEqual(t, calls[0].query, "Bytes=10&PartBytes=5", "typed query")
	mustEqual(t, calls[1].query, "Bytes=10&PartBytes=5&Tags=x&Tags=y", "untyped query")
}

func TestClientGivesTheLaunchAnIdempotencyKeyAndKeepsTheCallers(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"POST /api/runs/r1/queue":     {okAnswer(nil)},
	})
	client := newTestClient(t, api)
	ctx := context.Background()

	if err := client.Raw.QueueRun(ctx, QueueRunParams{ID: "r1", Body: &QueueRunRequest{}}); err != nil {
		t.Fatal(err)
	}
	if err := client.Raw.QueueRun(ctx, QueueRunParams{ID: "r1", Body: &QueueRunRequest{}}, WithIdempotencyKey("mine")); err != nil {
		t.Fatal(err)
	}
	if err := client.Raw.QueueRun(ctx, QueueRunParams{ID: "r1", IdempotencyKey: Ptr("given"), Body: &QueueRunRequest{}}); err != nil {
		t.Fatal(err)
	}
	launches := api.callsTo("/queue")
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(launches[0].header.Get("Idempotency-Key")) {
		t.Fatalf("generated key %q", launches[0].header.Get("Idempotency-Key"))
	}
	mustEqual(t, launches[1].header.Get("Idempotency-Key"), "mine", "caller's key")
	mustEqual(t, launches[2].header.Get("Idempotency-Key"), "given", "parameter's key")
}

func TestClientAnswersThePlatformsRefusalAsRefusedError(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"POST /api/runs/r1/queue":     {refusedAnswer("RUN_PLAN_OVER_BALANCE: The balance does not cover the plan.", 8173, 200)},
	})
	client := newTestClient(t, api)

	err := client.Raw.QueueRun(context.Background(), QueueRunParams{ID: "r1", Body: &QueueRunRequest{}})

	var refused *RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("got %T %v", err, err)
	}
	mustEqual(t, refused.Code, "RUN_PLAN_OVER_BALANCE", "code")
	mustEqual(t, refused.Message, "The balance does not cover the plan.", "message")
	mustEqual(t, *refused.ResultCode, 8173, "resultCode")
	mustEqual(t, refused.OperationID, "QueueRun", "operation")
	var any Error
	if !errors.As(err, &any) || any.Info().Code != "RUN_PLAN_OVER_BALANCE" {
		t.Fatal("the details are not read through sigvard.Error")
	}
	mustEqual(t, err.Error(), "sigvard: RUN_PLAN_OVER_BALANCE: The balance does not cover the plan.", "text")
}

func TestClientNamesThePermissionA403Lacks(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/runs/r1":            {refusedAnswer("PERMISSION_DENIED: runs:read", 403, 403)},
	})
	client := newTestClient(t, api)

	_, err := client.Raw.GetRun(context.Background(), GetRunParams{ID: "r1"})

	var denied *PermissionDeniedError
	if !errors.As(err, &denied) {
		t.Fatalf("got %T %v", err, err)
	}
	mustEqual(t, denied.Permission, "runs:read", "permission")
}

func TestClientExchangesAgainOnceWhenTheTokenIsRefusedThenFailsWithAuthenticationError(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {
			exchangeAnswer("org-1", 60), exchangeAnswer("org-1", 60),
			refusedAnswer("PAT_REVOKED: The key was revoked.", 401, 401),
		},
		"GET /api/runs/r1": {jsonAnswer(401, map[string]any{}), okAnswer(map[string]any{"id": "r1"}), jsonAnswer(401, map[string]any{})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()

	run, err := client.Raw.GetRun(ctx, GetRunParams{ID: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, string(run.ID), "r1", "id")
	_, err = client.Raw.GetRun(ctx, GetRunParams{ID: "r1"})
	var unauthenticated *AuthenticationError
	if !errors.As(err, &unauthenticated) {
		t.Fatalf("got %T %v", err, err)
	}
	mustEqual(t, unauthenticated.Code, "PAT_REVOKED", "code")
	mustLen(t, api.callsTo("/exchange"), 3, "exchanges")
}

func TestClientTurnsARefusedExchangeIntoAuthenticationError(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {refusedAnswer("PAT_EXPIRED: The key has ended.", 4011, 200)},
	})
	client := newTestClient(t, api)

	_, err := client.WhoAmI(context.Background())

	var unauthenticated *AuthenticationError
	if !errors.As(err, &unauthenticated) || unauthenticated.Code != "PAT_EXPIRED" {
		t.Fatalf("got %T %v", err, err)
	}
	if strings.Contains(err.Error(), "secret") {
		t.Fatal("the key is in the error")
	}
}

func TestClientRenewsTheAccessTokenBeforeItEnds(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 4), exchangeAnswer("org-1", 60)},
		"GET /api/runs/r1":            {okAnswer(map[string]any{"id": "r1"})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()

	for range 2 {
		if _, err := client.Raw.GetRun(ctx, GetRunParams{ID: "r1"}); err != nil {
			t.Fatal(err)
		}
	}
	mustLen(t, api.callsTo("/exchange"), 2, "exchanges")
}

func TestClientCallsAPublicOperationWithoutATokenAndUsesTheTokenSource(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"GET /api/billing/public/pricing": {okAnswer(map[string]any{"plans": []any{}})},
		"GET /api/runs/r1":                {okAnswer(map[string]any{"id": "r1"})},
	})
	client, err := NewClient(WithBaseURL(api.baseURL()), WithTokenSource(func(context.Context) (string, error) {
		return fakeJWT(map[string]any{"orgId": "org-2"}), nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := client.Raw.GetPublicPricing(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Raw.GetRun(ctx, GetRunParams{ID: "r1"}); err != nil {
		t.Fatal(err)
	}
	calls := api.allCalls()
	mustEqual(t, calls[0].header.Get("Authorization"), "", "public call's authorization")
	if !strings.HasPrefix(calls[1].header.Get("Authorization"), "Bearer ") {
		t.Fatal("the read carries no token")
	}
	mustEqual(t, client.OrganizationID(), "org-2", "organization")
	claims, err := client.WhoAmI(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, claims.OrganizationID, "org-2", "claims")
}

func TestClientRefusesWhatCannotBeCalled(t *testing.T) {
	var invalid *InvalidRequestError
	if _, err := NewClient(); !errors.As(err, &invalid) {
		t.Fatalf("no credentials: %v", err)
	}
	if _, err := NewClient(WithAPIKey("not-a-key")); !errors.As(err, &invalid) {
		t.Fatalf("a wrong key: %v", err)
	}
	api := newFakeAPI(t, map[string][]fakeAnswer{})
	client, err := NewClient(WithAccessToken(fakeJWT(map[string]any{})), WithBaseURL(api.baseURL()))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := client.Request(ctx, "ChatCompletions", nil, nil); !errors.As(err, &invalid) {
		t.Fatalf("an endpoint's call: %v", err)
	}
	if err := client.Request(ctx, "NoSuchOperation", nil, nil); !errors.As(err, &invalid) {
		t.Fatalf("an unknown operation: %v", err)
	}
	if _, err := client.Raw.GetRun(ctx, GetRunParams{ID: ""}); !errors.As(err, &invalid) {
		t.Fatalf("an empty path value: %v", err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestClientSharesTheSessionWithAClientOfOtherDefaults(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{
		"POST /api/auth/pat/exchange": {exchangeAnswer("org-1", 60)},
		"GET /api/runs/r1":            {okAnswer(map[string]any{"id": "r1"})},
	})
	client := newTestClient(t, api)
	ctx := context.Background()

	if _, err := client.Raw.GetRun(ctx, GetRunParams{ID: "r1"}); err != nil {
		t.Fatal(err)
	}
	other := client.WithOptions(WithTimeout(5*time.Second), WithHeader("X-Extra", "1"), WithAPIKey("sgvpat_other_key"))
	if _, err := other.Raw.GetRun(ctx, GetRunParams{ID: "r1"}); err != nil {
		t.Fatal(err)
	}
	mustLen(t, api.callsTo("/exchange"), 1, "exchanges")
	reads := api.callsTo("/runs/r1")
	mustEqual(t, reads[1].header.Get("X-Extra"), "1", "the other client's header")
	mustEqual(t, reads[0].header.Get("X-Extra"), "", "the first client's header")
	if other.Datasets == nil || other.Runs.Draft == nil || other.Inference.Endpoints == nil {
		t.Fatal("the other client's namespaces are not wired")
	}
}

func TestClientStopsAtACancelledContext(t *testing.T) {
	api := newFakeAPI(t, map[string][]fakeAnswer{"GET /api/runs/r1": {okAnswer(map[string]any{"id": "r1"})}})
	client, err := NewClient(WithAccessToken(fakeJWT(map[string]any{})), WithBaseURL(api.baseURL()))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.Raw.GetRun(ctx, GetRunParams{ID: "r1"})

	var canceled *CanceledError
	if !errors.As(err, &canceled) || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %T %v", err, err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestClientCloseRunsWhatWasRegistered(t *testing.T) {
	client, err := NewClient(WithAccessToken("t"))
	if err != nil {
		t.Fatal(err)
	}
	var closed []string
	client.onClose(func() error { closed = append(closed, "first"); return nil })
	client.onClose(func() error { closed = append(closed, "second"); return errors.New("boom") })

	err = client.Close()

	if err == nil || len(closed) != 2 || closed[0] != "second" {
		t.Fatalf("closed %v, err %v", closed, err)
	}
	if err := client.Close(); err != nil {
		t.Fatal("a second Close closes nothing again")
	}
}

func TestClientWiresEveryNamespace(t *testing.T) {
	client, err := NewClient(WithAccessToken("t"))
	if err != nil {
		t.Fatal(err)
	}
	namespaces := []any{
		client.Datasets, client.Datasets.Imports, client.Datasets.Revisions, client.Datasets.Hub,
		client.Models, client.Models.FineTuned, client.Functions,
		client.Planner, client.Planner.Requirements, client.Planner.History,
		client.Runs, client.Runs.Draft, client.Runs.Configurations, client.Runs.Trials, client.Runs.Exports,
		client.Checkpoints, client.Checkpoints.Exports, client.Checkpoints.Hub, client.Checkpoints.Tryouts,
		client.Evaluation, client.Evaluation.Blind, client.Evaluation.Comparisons, client.Evaluation.Scorings,
		client.Evaluation.Suites, client.Sweeps,
		client.Flows, client.Flows.Runs, client.Flows.Triggers, client.Flows.Templates, client.Flows.Reviews,
		client.Recipes, client.Inference, client.Inference.Endpoints, client.Inference.Keys, client.Inference.Benchmarks,
		client.Events, client.Webhooks,
		client.Billing, client.Billing.Receipts, client.Billing.Subscription, client.Billing.Storage,
		client.Billing.TopUps, client.Billing.AutoTopUp, client.Billing.Settings, client.Billing.Notices,
		client.Billing.Public,
		client.Organization, client.Organization.Slug, client.Organization.Invitations, client.Organization.Members,
		client.Organization.Positions, client.Organization.Settings,
		client.Tokens, client.Dashboard, client.Search, client.Notices, client.Notices.Run, client.Notices.Settings,
		client.Scenarios, client.Raw,
	}
	for i, namespace := range namespaces {
		if reflect.ValueOf(namespace).IsNil() {
			t.Fatalf("namespace %d is nil", i)
		}
	}
	if client.Datasets.client != client || client.Runs.Draft.client != client {
		t.Fatal("a namespace holds another client")
	}
}
