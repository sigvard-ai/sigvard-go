# Changelog

## 0.1.0 (2026-12-15)

- The client: `sigvard.NewClient` with functional options, the key exchange and its renewal (single-flight, one
  exchange again on 401), `WithTokenSource` and `WithAccessToken`, `WhoAmI`, `OrganizationID`, `WithOptions`, `Close`;
  per-call options `WithRequestTimeout`, `WithRequestMaxRetries`, `WithIdempotencyKey`, `WithRequestHeader`.
- The contract generated from the API reference: a type for every schema and a typed raw call of every published
  operation (`client.Raw.<OperationId>`), and the untyped `client.Request`.
- Transport: per-attempt timeouts, the context's cancellation and deadline, retries of reads and idempotent writes,
  `Retry-After` on 429, `Idempotency-Key` generated and kept across retries, plain writes never repeated and marked
  `MayHaveApplied` when their answer was lost.
- Typed errors matched with `errors.As` (`*RefusedError`, `*InvalidRequestError`, `*AuthenticationError`,
  `*PermissionDeniedError`, `*NotFoundError`, `*RateLimitError`, `*ServerError`, `*ConnectionError`, `*TimeoutError`,
  `*CanceledError`, `*UnexpectedStatusError`, `*LiveConnectionLimitError`) and the `sigvard.Error` interface; lists as
  a `*Pager` whose `All` is an `iter.Seq2`, with `sigvard.Collect`; `sigvard.Stream`; `sigvard.WaitFor`.
- Data: `client.Datasets` (catalogue and row paging, upload in parts with retries and abandon, imports, revisions,
  Hub, analysis, quality, personal data, `WaitFor`), `client.Models` (catalogue, Hub search, import, remote-code
  consent, fine-tuned models), `client.Functions`; `sigvard.FileFromPath` and `sigvard.File` for any reader.
- The live channel (`client.Events`): a built-in client over a built-in WebSocket (no dependency), typed topics
  (`sigvard.LiveTopics`, `sigvard.Subscribe`, `sigvard.On`), `Organization` for the whole organization's events,
  reconnect with a fresh token and resubscribe, `*LiveConnectionLimitError`.
- Training: `client.Planner` (starter settings, resolved settings, memory, requirements with a live `WaitFor`, ranked
  offers, cost, history), `client.Runs` (the shared draft written over the version read, `Launch` and `Relaunch` with
  the offer and both spending limits required and an idempotency key answered, pause, resume, cancel, saves and
  evaluations on demand, `WaitFor` following `run:{id}:status`, `Metrics` and `Events` streams that read the history,
  follow live, read the gap after a reconnect and end with the run, trials, exports), `client.Checkpoints` (pin, pick,
  download with `DownloadTo`, exports, Hub pushes, try-outs), `client.Evaluation` (answers, comparisons, scorings
  confirmed at the price accepted, suites, proof), `client.Sweeps`, `client.Flows` (the `sigvard.NewFlow()` builder,
  launch on the budget the caller names, flow runs with their `WaitFor` and timeline stream, triggers, templates,
  reviews read only).
- Recipes: `client.Recipes.Train` goes from the data to a launched run on the offer the caller's `PickOffer` chooses,
  with every spending limit required, the starter's parameter choices sent with the requirements and the draft, and
  every intermediate object answered in `TrainResult`.
- Inference: `client.Inference` (endpoints with `Start` on the offer the caller picks and `WaitFor`, keys, request
  journal, telemetry, samples, serving benchmarks) and `client.Inference.Client(endpointKey)`, package
  `sigvard/inference`: a small OpenAI-compatible client of an endpoint (chat and plain completions, streaming, the model
  list, `OpenAIOptions` for other OpenAI clients).
- Money, organization and keys: `client.Billing`, `client.Organization`, `client.Tokens`, `client.Dashboard`,
  `client.Search`, `client.Notices`, `client.Scenarios`; calls that spend money name their amount and carry an
  idempotency key; statements, receipts and exports come as an `io.ReadCloser`.
- Webhooks: `client.Webhooks` (List, Create, Enable, Disable, RotateSecret, Delete, Test, Deliveries) and package
  `sigvard/webhooks` with `Verify`, which checks a post's signature and time and answers the typed event.
- Documentation: the README's Go blocks are compiled examples (`example_test.go`), checked by a test so the README
  cannot drift from the module.
