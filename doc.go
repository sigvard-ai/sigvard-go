// Package sigvard is the Sigvard SDK for Go: one client for everything the Sigvard API allows (datasets, models,
// functions, planning, fine-tuning runs, saves, evaluation, sweeps, flows, endpoints, money, the organization and its
// keys, live updates and webhooks), typed from the published API reference, with the standard library only.
//
//	client, err := sigvard.NewClient(sigvard.WithAPIKey(os.Getenv("SIGVARD_API_KEY")))
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Close()
//
// The client exchanges the personal access key for a short-lived access token on its first call and renews it before
// it ends; the key is sent to the exchange route only and never logged. It is safe for concurrent use. Every call takes
// a context first: its cancellation stops the call, and its deadline bounds the call with its retries and waits.
//
// The areas of the platform hang off the client as fields (client.Datasets, client.Runs.Draft,
// client.Inference.Endpoints). client.Recipes.Train goes from the data to a launched run in one call, on the offer the
// caller's PickOffer chooses and with every spending limit required. Every published operation also has a typed raw
// call (client.Raw.<OperationId>) and an untyped one (client.Request), so nothing the API offers is out of reach.
//
// Calls that spend money take their limits as required fields and refuse to send without them; the writes the API
// takes an Idempotency-Key on carry one, kept across retries, and any other write is never repeated.
//
// Errors are typed: a refusal of the platform is a *RefusedError with its stable Code and the sentence the portal
// shows. Match a class with errors.As on its pointer type, or read the details of any of them with errors.As(err, &e)
// where e is a sigvard.Error.
//
// Long lists are a *Pager whose All is an iterator for range; long operations have a WaitFor whose deadline is the
// context's; a run's metrics and console, and any live topic (Subscribe, client.Events), are a *Stream. Package
// sigvard/inference calls an endpoint with its own key in the OpenAI shape, and package sigvard/webhooks checks
// webhook posts. The README's examples (example_test.go) show each of these.
package sigvard
