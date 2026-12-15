# Sigvard SDK for Go

The official Go client for the [Sigvard API](https://docs.sigvard.ai/api/guide): datasets, models, functions,
planning, fine-tuning runs, saves, evaluation, sweeps, flows, endpoints and their OpenAI-compatible calls, money, the
organization and its keys, live updates and webhooks, all typed from the API reference, with the standard library
only. It is in development (`0.x`) until its live proof; the [developer guide](https://docs.sigvard.ai/api/guide)
shows every step over HTTP, and [pkg.go.dev](https://pkg.go.dev/github.com/sigvard-ai/sigvard-go) lists every type
and method.

## Install

```sh
go get github.com/sigvard-ai/sigvard-go
```

Go 1.24 or later, on any platform Go builds for; no cgo and no dependencies (the live channel's WebSocket client is
built in). Package `sigvard` is the client; `sigvard/inference` calls an endpoint with its own key, and
`sigvard/webhooks` checks webhook posts.

## The key

Create a personal access key in the API portal (`https://api.sigvard.ai/app`, **Keys**), give it the scopes your
program needs, and keep it on your server.

```go
client, err := sigvard.NewClient(sigvard.WithAPIKey(os.Getenv("SIGVARD_API_KEY")))
if err != nil {
	log.Fatal(err)
}
defer client.Close()

claims, err := client.WhoAmI(ctx)
if err != nil {
	log.Fatal(err)
}
fmt.Println(claims.OrganizationID, claims.Permissions)
```

The client sends the key (`sgvpat_...`) only to the exchange route, keeps the 60-minute access token it answers in
memory, and exchanges again 5 minutes before it ends (concurrent calls share one exchange); a refused token is
exchanged once more and the call repeated. A program that already holds an access token passes
`sigvard.WithAccessToken`, or `sigvard.WithTokenSource` to be asked for a fresh one. Nothing is logged unless you pass
`sigvard.WithLogger` (a `*slog.Logger`), and never a key or a token. The client is safe for concurrent use: make one
per process and key.

Other options: `WithBaseURL` (default `https://tuning.sigvard.ai/api`), `WithTimeout` (60 seconds per attempt),
`WithMaxRetries` (2), `WithHTTPClient`, `WithHeader` and `WithHubURLs` for the live channel. `client.WithOptions(...)`
is a client with other defaults that shares the same session. Every call takes a `context.Context` first: cancel it to
stop the call, give it a deadline to bound the call with its retries and waits. Per-call options come last:
`sigvard.WithRequestTimeout`, `WithRequestMaxRetries`, `WithIdempotencyKey`, `WithRequestHeader`.

The blocks below go on from here, with `ctx` and `client` in scope.

## The main tasks

```go
// Data: an upload in parts, several at once, each retried; the dataset answered can be trained on.
file, err := sigvard.FileFromPath("train.jsonl")
if err != nil {
	log.Fatal(err)
}
dataset, err := client.Datasets.Upload(ctx, sigvard.DatasetUploadParams{File: file})
if err != nil {
	log.Fatal(err)
}

// The whole way to a launched run in one call: model, starter settings, requirements, the draft, the machine you
// pick. The launch spends money, up to SpendCapUsd and for at most MaxDurationMinutes.
result, err := client.Recipes.Train(ctx, sigvard.TrainParams{
	DatasetID: dataset.ID,
	Model:     "Qwen/Qwen2.5-0.5B-Instruct",
	PickOffer: func(offers []sigvard.CustomerRankedOfferView, _ *sigvard.CustomerRankedOffersView) (string, error) {
		for _, row := range offers {
			if row.Feasible && row.Offer.Availability == "Ready" {
				return row.Offer.ID, nil
			}
		}
		return "", nil // nothing picked: nothing is launched
	},
	SpendCapUsd:        5,
	MaxDurationMinutes: 120,
})
if err != nil {
	log.Fatal(err)
}

// Follow it: metrics as they come, then the end of the run.
metrics := client.Runs.Metrics(ctx, result.Run.ID, &sigvard.RunMetricsOptions{Names: []string{"train/loss"}})
for point, err := range metrics.All() {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(point.Step, point.Value)
}
run, err := client.Runs.WaitFor(ctx, result.Run.ID, nil) // a failed run answers *sigvard.UnexpectedStatusError
if err != nil {
	log.Fatal(err)
}

// Serve the run's result behind an endpoint and call it like the OpenAI API.
saves, err := client.Checkpoints.List(ctx, result.Run.ID)
if err != nil {
	log.Fatal(err)
}
var save sigvard.CheckpointView
for _, checkpoint := range saves {
	if checkpoint.IsResult {
		save = checkpoint
	}
}
endpointID, err := client.Inference.Endpoints.Create(ctx, sigvard.CreateDeployRequest{
	RunID:       sigvard.Ptr(string(run.ID)),
	Checkpoints: []sigvard.CheckpointRequest{{Step: sigvard.Ptr(save.Step), Name: sigvard.Ptr(save.Name)}},
})
if err != nil {
	log.Fatal(err)
}
offers, err := client.Inference.Endpoints.Offers(ctx, endpointID, nil)
if err != nil {
	log.Fatal(err)
}
for _, row := range offers.Offers {
	if row.Feasible {
		err = client.Inference.Endpoints.Start(ctx, endpointID, sigvard.StartEndpointParams{OfferID: row.Offer.ID})
		break
	}
}
if err != nil {
	log.Fatal(err)
}
endpoint, err := client.Inference.Endpoints.WaitFor(ctx, endpointID, nil) // until Running
if err != nil {
	log.Fatal(err)
}
key, err := client.Inference.Keys.Create(ctx, endpointID, sigvard.DeployKeyRequest{Name: sigvard.Ptr("my app"), Scope: sigvard.Ptr("Inference")})
if err != nil {
	log.Fatal(err)
}
chat, err := client.Inference.Client(key.Secret)
if err != nil {
	log.Fatal(err)
}
answer, err := chat.Chat.Completions.Create(ctx, inference.ChatCompletionCreateParams{
	Model:    endpoint.Slug,
	Messages: []inference.ChatMessage{{Role: "user", Content: "Hi"}},
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(answer.Choices[0].Message.Content)
```

`Recipes.Train` answers every object it made or read on its way in a `TrainResult`: the dataset, the model, the
starter settings, the requirements, the draft, the ranked offers, the offer picked, the planned cost and the launched
run. It keeps no state: if your program stops halfway, what it made is on the platform and the next call reads it.
Without the data, the model, `PickOffer` or one of the limits it sends nothing; when `PickOffer` picks nothing it
launches nothing and answers an `*InvalidRequestError`.

Each step is also there piece by piece, as the guide's pages show it: `client.Planner` (starter settings,
requirements, ranked offers, cost), `client.Runs.Draft` (the person's one draft, shared with the Tuning wizard and
written over the version read), `client.Runs.Launch` and `Relaunch` (the offer, the spend cap and the time limit are
required), `Pause`, `Resume`, `Cancel`, `SaveNow`, `EvaluateNow`, `client.Checkpoints` (pick, pin, download, exports
such as GGUF, Hub pushes, try-outs), `client.Evaluation`, `client.Sweeps`, `client.Flows` (with the `sigvard.NewFlow()`
builder), `client.Billing`, `client.Organization`, `client.Tokens` and `client.Webhooks`. Every published operation
also has a typed call by its operationId in `client.Raw` (`client.Raw.GetRun(ctx, sigvard.GetRunParams{ID: id})`),
and `client.Request` calls any of them untyped.

## Errors

A call answers its data or an error of one of these classes, each a pointer type matched with `errors.As`, each with
`Code`, `Message`, `Status`, `ResultCode`, `OperationID`, `RequestID` and `MayHaveApplied`:

| Class | When |
|---|---|
| `*RefusedError` | The platform read the request and refused it; `Code` is its stable code, such as `RUN_PLAN_OVER_BALANCE`, and `Message` the sentence the portal shows |
| `*InvalidRequestError` | A value could not be read, or the SDK refused the call before sending it (a spending call without its limits) |
| `*AuthenticationError` | The key was mistyped, revoked or expired |
| `*PermissionDeniedError` | The key lacks the scope, or its maker the permission, the message names |
| `*NotFoundError` | No such object in the key's organization |
| `*RateLimitError` | Over a rate limit after the retries; `Limit` says which one (`key`, `organization` or `caller`) and `RetryAfter` how long to wait |
| `*ServerError` | A passing failure that the retries did not outlast |
| `*ConnectionError`, `*TimeoutError`, `*CanceledError` | No answer came: the connection failed, the time limit or the context's deadline passed (`errors.Is(err, context.DeadlineExceeded)`), or the context was cancelled (`errors.Is(err, context.Canceled)`) |
| `*UnexpectedStatusError` | A wait saw its object end otherwise (a run that failed while you waited for completed); `Object` holds it as it ended |
| `*LiveConnectionLimitError` | The organization's limit of live connections closed this one |

```go
_, err = client.Runs.Launch(ctx, draft.ID, sigvard.LaunchParams{
	OfferID: offerID, SpendCapUsd: 5, MaxDurationMinutes: 120, DraftStamp: draft.Stamp,
})
var refused *sigvard.RefusedError
switch {
case errors.As(err, &refused) && refused.Code == "RUN_PLAN_OVER_BALANCE":
	fmt.Println("Top up first:", refused.Message)
case err != nil:
	var failure sigvard.Error
	if errors.As(err, &failure) {
		log.Fatal(failure.Info().Code, failure.Info().RequestID, err)
	}
	log.Fatal(err)
}
```

`sigvard.Error` is the interface every class has: `errors.As(err, &failure)` reads the details whatever the class. An
error's text never holds a key or a token.

## Retries and idempotency

Reads are retried on a rate limit (after the time `Retry-After` gives), a passing failure and a lost connection, up to
`WithMaxRetries` times with a growing, jittered wait. The writes the reference takes an `Idempotency-Key` on, such as a
launch and a relaunch, carry one the SDK makes (or yours, with `sigvard.WithIdempotencyKey`) and are retried with the
same key, so they happen once; the launched run answers its key too. Any other write is not repeated: its error's
`MayHaveApplied` says whether it may have been applied, so read the object before you try again.

```go
launched, err := client.Runs.Launch(ctx, draft.ID, params)
if err != nil {
	log.Fatal(err)
}
// Sent again with the key it answered (within 24 hours), the launch answers the first one: nothing is rented twice.
again, err := client.Runs.Launch(ctx, draft.ID, params, sigvard.WithIdempotencyKey(launched.IdempotencyKey))
if err != nil {
	log.Fatal(err)
}
fmt.Println(again.ID == launched.ID)

// A write without a key is never repeated: when its answer was lost, read the object before trying again.
err = client.Inference.Endpoints.Start(ctx, endpointID, sigvard.StartEndpointParams{OfferID: offerID})
var failure sigvard.Error
if errors.As(err, &failure) && failure.Info().MayHaveApplied {
	endpoint, err := client.Inference.Endpoints.Get(ctx, endpointID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(endpoint.Status)
}
```

## Pages

A long list is a `*sigvard.Pager`: its `All(ctx)` is an iterator for `range` that asks for the next page as the loop
reaches it, whatever paging style the route has (offsets, cursors, page numbers). `Pages(ctx)` gives the pages
themselves, `Page(ctx, cursor)` reads one, and `sigvard.Collect(seq, max)` gathers up to `max` items.

```go
for row, err := range client.Datasets.Rows(datasetID, &sigvard.DatasetRowsOptions{Limit: 100}).All(ctx) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(row)
}
firstFive, err := sigvard.Collect(client.Models.Search(&sigvard.SearchHubParams{Query: sigvard.Ptr("qwen2.5")}).All(ctx), 5)
if err != nil {
	log.Fatal(err)
}
```

## Waits

Every long operation has a `WaitFor`: datasets and their imports, requirements, runs, exports, Hub pushes, try-outs,
scorings, sweeps, flow runs, endpoints, benchmarks and top-ups. A wait reads the object, follows its live topic (and
polls with a growing interval where the topic cannot be followed), answers the object once it reaches what its
options' `Until` names (`sigvard.Terminal` for any end, or `UntilFunc`), and answers an `*UnexpectedStatusError` when
it ends otherwise. Its deadline is the context's; `OnUpdate` sees every state read. Ending a wait never stops what it
waited for. `sigvard.WaitFor` itself is there for anything else:

```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
defer cancel()
model, err := sigvard.WaitFor(ctx, sigvard.WaitSpec[*sigvard.ModelView]{
	Read: func(ctx context.Context) (*sigvard.ModelView, error) {
		return client.Models.Get(ctx, "Qwen/Qwen2.5-0.5B-Instruct")
	},
	Done: func(model *sigvard.ModelView) bool {
		return model.Status == sigvard.ModelStatusParameterized || model.Status == sigvard.ModelStatusReady
	},
	Ended:    func(model *sigvard.ModelView) bool { return model.Status == sigvard.ModelStatusFailed },
	Describe: "the model",
})
```

## Streams and live updates

`client.Runs.Metrics` and `client.Runs.Events` are a `*sigvard.Stream`: they read the history, follow the run live,
read what was missed after a reconnect, give nothing twice, and end with the run. `sigvard.Subscribe` follows any topic
of the hubs, typed by its payload (`sigvard.TopicRunStatus`, ...; `sigvard.LiveTopics()` lists them with the scopes
they need), and `client.Events.Organization` follows the whole organization (with `events:read`). Read a stream with
`range stream.All()`, which closes it when the loop ends, or with `Next`, `Current`, `Err` and `Close`. The client
reconnects with a fresh token and subscribes again by itself; the limit of live connections per organization closes
one with `*LiveConnectionLimitError`. `client.Close()` closes every live connection.

```go
statuses, err := sigvard.Subscribe(ctx, client.Events, sigvard.TopicRunStatus, runID)
if err != nil {
	log.Fatal(err)
}
for frame, err := range statuses.All() { // the stream is closed when the loop ends
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(frame.Status)
	if sigvard.IsRunTerminal(frame.Status) {
		break
	}
}

events, err := client.Events.Organization(ctx) // every run, sweep, flow and endpoint; needs events:read
if err != nil {
	log.Fatal(err)
}
defer events.Close()
for events.Next() {
	event := events.Current()
	fmt.Println(event.Pattern, event.Topic)
}
if err := events.Err(); err != nil {
	log.Fatal(err)
}
```

## Files

An upload takes a `sigvard.File`: `sigvard.FileFromPath` reads a file on disk part by part, never whole in memory, and
any `io.Reader` works with its name and size. The parts go 4 at a time, each sent again alone after a passing failure;
cancelling the context abandons the upload. `client.Checkpoints.DownloadTo` writes a save's files into a folder, 4
byte ranges at a time, reading the signed links again when they expire. Files the API answers (statements, receipts,
exports) are an `io.ReadCloser` you close.

```go
file, err := sigvard.FileFromPath("train.jsonl") // read part by part, never whole in memory
if err != nil {
	log.Fatal(err)
}
dataset, err := client.Datasets.Upload(ctx, sigvard.DatasetUploadParams{
	File:       file,
	OnProgress: func(p sigvard.UploadProgress) { fmt.Println(p.SentBytes, "of", p.TotalBytes) },
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(dataset.ID)

downloaded, err := client.Checkpoints.DownloadTo(ctx, runID, saveName, "./model", nil)
if err != nil {
	log.Fatal(err)
}
fmt.Println(downloaded.Files)
```

## The inference client

`client.Inference.Client(endpointKey)` answers a small OpenAI-compatible client of one endpoint (package
`sigvard/inference`): `Chat.Completions.Create` and `CreateStream`, `Completions`, `Models.List`. It is called with
one of the endpoint's own keys (`client.Inference.Keys.Create` answers it once), never with a personal key, which it
refuses; `inference.NewClient(key)` makes one without a Sigvard client. Its `OpenAIOptions()` give the base URL and key
to any other OpenAI client instead. The main tasks above show a call.

## Webhooks

Manage the organization's webhooks with `client.Webhooks` (a key with `org:admin`, made by an owner): `List`, `Create`,
`Enable`, `Disable`, `RotateSecret`, `Delete`, `Test` and `Deliveries`. `Create` and `RotateSecret` take your secret
(32 to 512 printable characters) or generate one and answer it once: keep it, it is never answered again.

```go
webhook, err := client.Webhooks.Create(ctx, sigvard.CreateWebhookInput{
	URL:   "https://example.com/sigvard/events",
	Kinds: []string{string(webhooks.EventRunCompleted), string(webhooks.EventRunFailed), string(webhooks.EventEndpointReady)},
})
if err != nil {
	log.Fatal(err)
}
saveSecret(webhook.Secret) // answered once: keep it
if _, err := client.Webhooks.Test(ctx, webhook.ID); err != nil {
	log.Fatal(err)
}
```

Check every post with `webhooks.Verify` from `github.com/sigvard-ai/sigvard-go/webhooks`. It recomputes the
`Sigvard-Signature` header (`t=<unix seconds>,v1=<hex>`, the HMAC-SHA256 of `t`, a full stop and the raw body, keyed by
the secret; the older `X-Sigvard-Signature` with `X-Sigvard-Timestamp` is read too), compares in constant time, refuses
a time more than 300 seconds from now (`webhooks.WithTolerance` changes it), and answers the typed event; otherwise a
`*webhooks.SignatureError`. Answer 2xx once the event is stored: a post without a 2xx is tried again for about seven
hours with the same event `ID`, so treat an `ID` you have seen as a repeat. While you rotate, pass the other secret
with `webhooks.WithOtherSecrets`.

It needs the **raw body**, exactly as received: a body decoded and encoded again does not verify.

```go
http.HandleFunc("POST /sigvard/events", func(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	event, err := webhooks.Verify(body, r.Header, os.Getenv("SIGVARD_WEBHOOK_SECRET"))
	if err != nil {
		http.Error(w, "signature refused", http.StatusBadRequest)
		return
	}
	if event.Type == webhooks.EventRunCompleted {
		onCompleted(event.Run)
	}
	w.WriteHeader(http.StatusNoContent) // answer 2xx once stored; a repeat carries an event ID already seen
})
```

`webhooks.Event` is told apart by `Type`: `run.*` events carry `Run` (with its `Checkpoint` in `run.checkpoint_saved`
and its `Problem` in `run.overfitting` and `run.diverged`), `flow.*` carry `Flow`, `billing.*` carry `Billing`,
`endpoint.ready` carries `Endpoint`, and `webhook.test` only the common fields. A Slack-format webhook's posts are not
events and do not verify as one.

## Go versions

Go 1.24 or later (`go.mod` says `go 1.24`: range-over-func iterators and `omitzero`). Each change is tested on Go 1.24
and on the newest stable release. The module has no dependencies and needs no cgo.

## Versions

Semantic versions, `v0.x` until the live proof, then `v1.0.0`; `sigvard.Version` holds the version, sent with every
request. A new route or field of the API is a minor version; a breaking change of the API, which the
[API changelog](https://docs.sigvard.ai/api-changelog.json) announces first, is a major version (with Go's `/v2`
module path). `CHANGELOG.md` lists each release.

## License

MIT.
