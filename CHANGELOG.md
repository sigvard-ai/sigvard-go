# Changelog

## 0.2.0 (2026-12-16)

The API gained optional fields and a refusal code; nothing an earlier caller sends or reads changes meaning, except
the two fractions of a run's dataset facts and the row fingerprints of a save's metrics, which moved (below).

- Refusal codes: a `Refusal...` constant for every code a refusal of the API starts its message with
  (`sigvard.RefusalLaunchNeedsConfirmation`, ...) and `sigvard.RefusalCodes`, so `Error.Code` can be compared against a
  known name. `RUN_CHANGED_MEANWHILE` now says what changed in the meantime.
- Launch confirmation: `QueueRunRequest.Confirm` (in `RunLaunchParams.Queue`). A launch the sanity check of the run's
  settings flags (a few rows, a handful of steps, many passes, a full fine-tune on a few tokens, a held-out share that
  holds no row) is refused with `LAUNCH_NEEDS_CONFIRMATION`, each check on a line of its own; `Queue.Confirm` set to
  true launches it as it is. The plan's training steps list those checks with what was measured and the threshold
  (`TrainingStepsPlan.LaunchChecks`, `TrainingLaunchCheck`).
- A launch that names no `Substitution` accepts `same-card`: the same card from another host, within a price bound,
  when the picked offer is gone (`none` keeps the offer alone, `equivalent` any card the run fits).
- Optimizer state: `RunConfig.KeepOptimizerState` (and the machines' config) chooses whether a save keeps the
  optimizer's state; nil keeps it, as before. The evaluation cadence answers `UploadedSaves`, how many saves the run
  uploads.
- Scored rows: a checkpoint, a save of the overview, checkpoint zero and an exported checkpoint's manifest name the
  rows they were scored on (`ScoredRows`, a `CheckpointRowSetView` per set with its fingerprint and count). The row
  fingerprints (`rows/*`) are no longer part of a save's `Metrics`.
- A run's split is told by its rows: `RunDatasetFactsView` keeps `TrainRows`, `ValidationRows` and `TestRows` and no
  longer has `HoldoutFraction` and `ValidationFraction` (the config's `HoldoutFraction` stays the one split a caller
  sets).
- Held-out answers against the reference: each evaluation pair answers `BaseAnswer`, `TunedAnswer` (whether each says
  the reference) and its `Outcome` (`regressed`, `fixed`, `kept`, `still_differs`, `unjudged`), regressions first, and
  the evaluation counts the pairs by outcome (`Answers`, `RunEvaluationAnswersView`). An answer cut at the token limit
  is counted apart, never as wrong.
- Cost: a run's cost is one figure across its answers, and every amount and lease cost says what it rests on
  (`Basis`: `RunCostViewBasisProviderInvoice`, `...Measured` or `...Estimated`, and the same for `RunLeaseCostView`);
  the cost answers the bytes the machines downloaded and uploaded (`DownloadedBytes`, `UploadedBytes`) and the
  breakdown's traffic part its `Bytes`. An ended run whose sum is not final yet answers `Pending`
  (`*RunCostPendingView`: machines still being given back, those awaiting their final figure, `FinalBy` and a
  sentence).
- Each charge or settlement in a run's lifecycle after a lease's work ended carries a `Note` saying what it is.
- The estimate's setup cost tells the download of the environment, model and data apart, as traffic with its
  gigabytes (`DownloadCost`, `DownloadText`), from renting and preparing the machine (`HoldText`).
- One base for comparison: a run's baseline names checkpoint zero's figure where it scored the base apart, and which
  comparison reads which (`RunBaselineView.Note`).
- Every request, the inference client's and the live hub's negotiation and WebSocket included, sends
  `User-Agent: sigvard-go/<version> go/<go version> <os>/<arch>` (e.g. `sigvard-go/0.2.0 go/1.23.4 windows/amd64`),
  so the server sees which SDK, Go and operating system call it; nothing that names a machine or a person.
  `X-Sigvard-Client` is unchanged. `WithHeader` (of both packages) stores the header under its canonical name, so a
  `User-Agent` given in any letter case replaces the SDK's.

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
