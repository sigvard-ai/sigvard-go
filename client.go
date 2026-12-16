package sigvard

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/sigvard-ai/sigvard-go/internal/useragent"
)

// DefaultBaseURL is the default address of the API.
const DefaultBaseURL = "https://tuning.sigvard.ai/api"

var pathParam = regexp.MustCompile(`\{([^}]+)\}`)

// Client is the Sigvard API client. Make one per process per key: it holds the session, exchanges the key
// once and renews the access token before it ends. It is safe for concurrent use.
//
//	client, err := sigvard.NewClient(sigvard.WithAPIKey(os.Getenv("SIGVARD_API_KEY")))
//	if err != nil {
//		return err
//	}
//	defer client.Close()
type Client struct {
	// Datasets: upload, import, rows, analysis, quality, revisions.
	Datasets *DatasetsService
	// Models: the organization's models, the Hub search, fine-tuned models.
	Models *ModelsService
	// Functions: custom loss and reward functions.
	Functions *FunctionsService
	// Planner: starter settings, requirements, machine offers, time and cost.
	Planner *PlannerService
	// Runs: draft, launch, control, metrics, events, cost, waits.
	Runs *RunsService
	// Checkpoints: a run's saves; download, export, Hub push, add to Models.
	Checkpoints *CheckpointsService
	// Evaluation: answers, comparisons, scorings and proof.
	Evaluation *EvaluationService
	// Sweeps over a run's settings.
	Sweeps *SweepsService
	// Flows, their runs, triggers and reviews.
	Flows *FlowsService
	// Recipes: compositions of the steps for the common paths, every spending limit required.
	Recipes *RecipesService
	// Inference endpoints, their keys and telemetry, and calls to an endpoint.
	Inference *InferenceService
	// Events: live updates over the hubs.
	Events *EventsService
	// Webhooks: the organization's webhooks.
	Webhooks *WebhooksService
	// Billing: money; balance, spend, statements, plans, top-ups.
	Billing *BillingService
	// Organization: members, invitations, positions, settings.
	Organization *OrganizationService
	// Tokens: personal access keys by API.
	Tokens *TokensService
	// Dashboard: the organization's dashboard figures.
	Dashboard *DashboardService
	// Search: the unified search.
	Search *SearchService
	// Notices: notices and notifications.
	Notices *NoticesService
	// Scenarios: the catalogue and the ones started.
	Scenarios *ScenariosService
	// Raw holds a typed call of every published operation, by its operationId.
	Raw *RawService

	config    clientConfig
	session   *session
	transport *transport

	closeMu sync.Mutex
	closers []func() error
}

// NewClient makes a client. It makes no call: the first call exchanges the key.
func NewClient(opts ...Option) (*Client, error) {
	config := clientConfig{baseURL: DefaultBaseURL, timeout: 60 * time.Second, maxRetries: 2}
	for _, opt := range opts {
		if opt != nil {
			opt(&config)
		}
	}
	if config.apiKey == "" && config.accessToken == "" && config.tokenSource == nil {
		return nil, invalid("Give WithAPIKey (a personal access key), WithAccessToken or WithTokenSource.")
	}
	if config.apiKey != "" && !strings.HasPrefix(config.apiKey, "sgvpat_") {
		return nil, invalid("The API key is a personal access key that starts with sgvpat_.")
	}
	c := &Client{config: config.clone()}
	var exchange func(ctx context.Context) (accessToken, error)
	if config.apiKey != "" {
		apiKey := config.apiKey
		exchange = func(ctx context.Context) (accessToken, error) { return c.exchange(ctx, apiKey) }
	}
	c.session = newSession(config.accessToken, exchange, config.tokenSource)
	c.wire()
	return c, nil
}

// WithOptions answers a client that shares this one's session (its access token and renewals) with other defaults.
// Options that give a key, an access token or a token source are ignored: the session is this one's.
func (c *Client) WithOptions(opts ...Option) *Client {
	config := c.config.clone()
	for _, opt := range opts {
		if opt != nil {
			opt(&config)
		}
	}
	config.apiKey, config.accessToken, config.tokenSource = c.config.apiKey, c.config.accessToken, c.config.tokenSource
	other := &Client{config: config, session: c.session}
	other.wire()
	return other
}

// wire makes the transport and the namespaces of a client whose config and session are set.
func (c *Client) wire() {
	httpClient := c.config.httpClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	headers := map[string]string{
		"X-Sigvard-Client": "sigvard-go/" + Version,
		"User-Agent":       useragent.Build(Version),
	}
	for name, value := range c.config.headers {
		headers[name] = value
	}
	c.transport = &transport{config: transportConfig{
		baseURL:    c.config.baseURL,
		httpClient: httpClient,
		timeout:    c.config.timeout,
		maxRetries: c.config.maxRetries,
		headers:    headers,
		session:    c.session,
		logger:     c.config.logger,
		sleep:      sleepContext,
		random:     rand.Float64,
	}}
	c.Raw = &RawService{client: c}
	c.Datasets = newDatasetsService(c)
	c.Models = newModelsService(c)
	c.Functions = newFunctionsService(c)
	c.Planner = newPlannerService(c)
	c.Runs = newRunsService(c)
	c.Checkpoints = newCheckpointsService(c)
	c.Evaluation = newEvaluationService(c)
	c.Sweeps = newSweepsService(c)
	c.Flows = newFlowsService(c)
	c.Recipes = newRecipesService(c)
	c.Inference = newInferenceService(c)
	c.Events = newEventsService(c)
	c.Webhooks = newWebhooksService(c)
	c.Billing = newBillingService(c)
	c.Organization = newOrganizationService(c)
	c.Tokens = newTokensService(c)
	c.Dashboard = newDashboardService(c)
	c.Search = newSearchService(c)
	c.Notices = newNoticesService(c)
	c.Scenarios = newScenariosService(c)
}

// OrganizationID answers the organization the key belongs to, once the client holds an access token (after its first
// call, or WhoAmI); empty before.
func (c *Client) OrganizationID() string {
	claims, _ := c.session.claims()
	return claims.OrganizationID
}

// WhoAmI gets an access token if none is held, and answers its organization and permissions.
func (c *Client) WhoAmI(ctx context.Context) (TokenClaims, error) {
	if ctx.Err() != nil {
		return TokenClaims{}, contextError(ctx, "", "The call")
	}
	if _, err := c.session.token(ctx); err != nil {
		return TokenClaims{}, err
	}
	claims, ok := c.session.claims()
	if !ok {
		return TokenClaims{Permissions: []string{}}, nil
	}
	return claims, nil
}

// Close closes what the client holds open (the live connections, once there are any). The client can still make
// calls afterwards; a later subscription opens a connection again.
func (c *Client) Close() error {
	c.closeMu.Lock()
	closers := c.closers
	c.closers = nil
	c.closeMu.Unlock()
	var errs []error
	for i := len(closers) - 1; i >= 0; i-- {
		if err := closers[i](); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// onClose registers what Close closes (the live channel registers its connections).
func (c *Client) onClose(closer func() error) {
	c.closeMu.Lock()
	defer c.closeMu.Unlock()
	c.closers = append(c.closers, closer)
}

// Request calls any published operation by its operationId: args holds the path, query and header parameters by
// their names in the reference and the body; out (a pointer, or nil) receives the envelope's data, or, for a file, an
// *io.ReadCloser the caller closes. Prefer the typed call of client.Raw, or a namespace's method.
func (c *Client) Request(ctx context.Context, operationID string, args *RequestArgs, out any, opts ...RequestOption) error {
	return c.do(ctx, operationID, args, out, opts)
}

// do calls a published operation. Hand-written methods call an operation through it with the operationId written
// out, `c.do(ctx, "ListDatasets", args, &out, opts)` (or through the typed `c.Raw.ListDatasets(...)`): the contract
// guard (tools/test_generate_go_sdk.py) reads those calls to know which operations a namespace wraps.
func (c *Client) do(ctx context.Context, operationID string, args *RequestArgs, out any, opts []RequestOption) error {
	op, ok := operationTable[operationID]
	if !ok {
		return invalidFor(operationID, "No published operation "+operationID+".")
	}
	if op.Credential == CredentialEndpointKey {
		return invalidFor(operationID, operationID+" is called with an endpoint's key on the inference host, not with this client.")
	}
	if args == nil {
		args = &RequestArgs{}
	}
	var missing string
	path := pathParam.ReplaceAllStringFunc(op.Path, func(match string) string {
		name := match[1 : len(match)-1]
		values := paramValues(args.Path[name])
		if len(values) == 0 || values[0] == "" {
			if missing == "" {
				missing = name
			}
			return match
		}
		return url.PathEscape(values[0])
	})
	if missing != "" {
		return invalidFor(operationID, operationID+" needs path."+missing+".")
	}
	call := newRequestConfig(opts)
	header := make(map[string]string, len(args.Header)+1)
	for name, value := range args.Header {
		header[name] = value
	}
	retry := retryOnce
	if op.Method == http.MethodGet || op.ReadOnly {
		retry = retryRead
	}
	if op.IdempotencyHeader {
		if header["Idempotency-Key"] == "" {
			header["Idempotency-Key"] = call.idempotencyKey
			if header["Idempotency-Key"] == "" {
				header["Idempotency-Key"] = newIdempotencyKey()
			}
		}
		retry = retryIdempotent
	}
	answer := op.Answer
	if call.fileAnswer {
		answer = AnswerFile
	}
	auth := authAccessToken
	if op.Credential == CredentialNone {
		auth = authNone
	}
	return c.transport.send(ctx, transportRequest{
		method:      op.Method,
		path:        path,
		query:       args.Query,
		header:      header,
		body:        args.Body,
		bodyKind:    op.Body,
		answer:      answer,
		auth:        auth,
		retry:       retry,
		operationID: operationID,
	}, call, out)
}

// exchange trades the key for an access token. The exchange refuses a wrong, revoked or ended key with `PAT_*`: to the
// caller that is a key that does not authenticate, whatever the status.
func (c *Client) exchange(ctx context.Context, apiKey string) (accessToken, error) {
	var answer struct {
		AccessToken string `json:"accessToken"`
		ExpiresAt   string `json:"expiresAt"`
	}
	err := c.transport.send(ctx, transportRequest{
		method:      http.MethodPost,
		path:        "/api/auth/pat/exchange",
		auth:        authBearer,
		bearer:      apiKey,
		retry:       retryRead,
		operationID: "ExchangePersonalAccessToken",
	}, requestConfig{}, &answer)
	if err != nil {
		var refused *RefusedError
		if errors.As(err, &refused) {
			return accessToken{}, &AuthenticationError{&ErrorInfo{Code: refused.Code, Message: refused.Message,
				Status: refused.Status, ResultCode: refused.ResultCode, OperationID: refused.OperationID,
				RequestID: refused.RequestID, Cause: err}}
		}
		return accessToken{}, err
	}
	token := accessToken{token: answer.AccessToken}
	if expiresAt, err := time.Parse(time.RFC3339Nano, answer.ExpiresAt); err == nil {
		token.expiresAt = expiresAt
	}
	return token, nil
}

func invalid(message string) error {
	return &InvalidRequestError{&ErrorInfo{Message: message}}
}

func invalidFor(operationID, message string) error {
	return &InvalidRequestError{&ErrorInfo{Message: message, OperationID: operationID}}
}
