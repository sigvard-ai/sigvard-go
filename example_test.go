package sigvard_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sigvard-ai/sigvard-go"
	"github.com/sigvard-ai/sigvard-go/inference"
	"github.com/sigvard-ai/sigvard-go/webhooks"
)

// The examples are compiled with the tests but never run: each one calls the platform. Every Go block of README.md is
// taken from one of them, and TestReadmeGoBlocksAreCompiledExamples fails when a block is not, so the README cannot
// drift from the module.

// exampleClient answers the client the examples use.
func exampleClient() *sigvard.Client {
	client, err := sigvard.NewClient(sigvard.WithAPIKey(os.Getenv("SIGVARD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	return client
}

func ExampleNewClient() {
	ctx := context.Background()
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
}

func ExampleRecipesService_Train() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close()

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
}

func Example_errors() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close()
	draft, err := client.Runs.Draft.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	offerID := "the offer you picked from client.Planner.Offers"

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
}

func Example_idempotency() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close()
	draft, err := client.Runs.Draft.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	params := sigvard.LaunchParams{OfferID: "o1", SpendCapUsd: 5, MaxDurationMinutes: 120, DraftStamp: draft.Stamp}
	endpointID, offerID := "the endpoint's id", "the offer you picked"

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
}

func ExamplePager() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close()
	datasetID := "the dataset's id"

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
	fmt.Println(len(firstFive))
}

func ExampleWaitFor() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close()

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
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(model.Status)
}

func ExampleSubscribe() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close() // closes every live connection
	runID := "the run's id"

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
}

func ExampleFileFromPath() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close()
	runID, saveName := "the run's id", "the save's name"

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
}

func ExampleWebhooksService_Create() {
	ctx := context.Background()
	client := exampleClient()
	defer client.Close()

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
}

func Example_webhookHandler() {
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
}

func saveSecret(string)         {}
func onCompleted(*webhooks.Run) {}

// TestReadmeGoBlocksAreCompiledExamples fails when a Go block of README.md is not, line for line, part of an example
// of this file (indentation and blank lines aside).
func TestReadmeGoBlocksAreCompiledExamples(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	examples, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	compiled := exampleLines(string(examples))
	blocks := 0
	for _, part := range strings.Split(string(readme), "```go\n")[1:] {
		block, _, closed := strings.Cut(part, "```")
		if !closed {
			t.Fatal("a Go block of README.md is not closed")
		}
		blocks++
		if !strings.Contains(compiled, exampleLines(block)) {
			t.Errorf("README.md has a Go block no example compiles; put it in example_test.go:\n%s", block)
		}
	}
	if blocks == 0 {
		t.Fatal("README.md has no Go block")
	}
}

// exampleLines answers code with every line trimmed and blank lines left out, one line each.
func exampleLines(code string) string {
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(code, "\r\n", "\n"), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return "\n" + strings.Join(lines, "\n") + "\n"
}
