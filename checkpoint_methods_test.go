package sigvard

import (
	"context"
	"errors"
	"io"
	"testing"
)

// The Go form of the TypeScript SDK's test/training.test.ts for checkpoints, evaluation, sweeps and flows (roadmap
// item F50.5).

func TestResultsSpendingCallsNameTheirMachineOrTheirPrice(t *testing.T) {
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"POST /api/checkpoints/r1/saves/step-400/exports": {okAnswer(map[string]any{"id": "x1", "status": "queued"})},
		"POST /api/checkpoints/r1/saves/step-400/tryouts": {okAnswer(map[string]any{"id": "t1", "status": "queued"})},
		"POST /api/runs/comparison-scorings/c1/confirm":   {okAnswer(map[string]any{"id": "c1", "status": "confirmed"})},
	})
	ctx := context.Background()
	_, err := client.Checkpoints.Exports.Start(ctx, "r1", "step-400", StartExportParams{Format: "gguf"})
	mustRefuse(t, err, "offerId")
	_, err = client.Checkpoints.Exports.Start(ctx, "r1", "step-400", StartExportParams{OfferID: Ptr("o1")})
	mustRefuse(t, err, "format")
	_, err = client.Checkpoints.Tryouts.Start(ctx, "r1", "step-400", StartTryoutParams{})
	mustRefuse(t, err, "prompts")
	_, err = client.Evaluation.Scorings.Confirm(ctx, "c1", ConfirmComparisonScoringRequest{})
	mustRefuse(t, err, "acceptedGrossUsd")
	mustLen(t, resultsSeen(api), 0, "calls before the limits are named")

	if _, err := client.Checkpoints.Exports.Start(ctx, "r1", "step-400", StartExportParams{Format: "gguf", Quantization: Ptr("q4_k_m"), OfferID: Ptr("o2")}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Checkpoints.Exports.Start(ctx, "r1", "step-400", StartExportParams{Format: "safetensors", CheapestOffer: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Checkpoints.Tryouts.Start(ctx, "r1", "step-400", StartTryoutParams{Prompts: []string{"hi"}, OfferID: "o3"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Checkpoints.Tryouts.Start(ctx, "r1", "step-400", StartTryoutParams{Prompts: []string{"hi"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Evaluation.Scorings.Confirm(ctx, "c1", ConfirmComparisonScoringRequest{AcceptedGrossUsd: Ptr(1.25)}); err != nil {
		t.Fatal(err)
	}
	mustLines(t, resultsSeen(api), []string{
		`POST /checkpoints/r1/saves/step-400/exports {"format":"gguf","quantization":"q4_k_m","offerId":"o2"}`,
		`POST /checkpoints/r1/saves/step-400/exports {"format":"safetensors"}`,
		`POST /checkpoints/r1/saves/step-400/tryouts {"prompts":["hi"],"offerId":"o3"}`,
		`POST /checkpoints/r1/saves/step-400/tryouts {"prompts":["hi"]}`,
		`POST /runs/comparison-scorings/c1/confirm {"acceptedGrossUsd":1.25}`,
	})
}

func TestResultsCallEachReadOnItsRouteWithItsArguments(t *testing.T) {
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/checkpoints":                            {okAnswer([]any{})},
		"GET /api/checkpoints/r1/saves/step-400/download": {okAnswer(map[string]any{"parts": []any{}})},
		"PUT /api/checkpoints/r1/saves/step-400/pin":      {okAnswer(nil)},
		"POST /api/checkpoints/r1/saves/step-400/model":   {okAnswer(map[string]any{"id": "m9"})},
		"GET /api/checkpoints/r1/saves/step-400/file":     {fileAnswerWith("text/markdown", "# card")},
		"GET /api/experiments/compare":                    {okAnswer(map[string]any{"runs": []any{}})},
		"GET /api/runs/comparisons": {
			okAnswer(map[string]any{"items": []any{map[string]any{"id": "c1"}}, "hasMore": true}),
			okAnswer(map[string]any{"items": []any{map[string]any{"id": "c2"}}, "hasMore": false}),
		},
		"GET /api/runs/r1/proof/report/pdf": {fileAnswerWith("application/pdf", "%PDF")},
		"POST /api/flows/check":             {okAnswer([]string{"Stage dpo has no data."})},
		"GET /api/flows/f1/timeline":        {okAnswer([]any{})},
		"GET /api/flows/reviews/mine":       {okAnswer([]any{})},
	})
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := client.Checkpoints.List(ctx, "r1")
	must(err)
	_, err = client.Checkpoints.Download(ctx, "r1", "step-400", &CheckpointDownloadQuery{Variant: Ptr("merged")})
	must(err)
	must(client.Checkpoints.Pin(ctx, "r1", "step-400"))
	model, err := client.Checkpoints.AddToModels(ctx, "r1", "step-400", &AddCheckpointToModelsRequest{Name: Ptr("support-v3")})
	must(err)
	mustEqual(t, model.ID, "m9", "model added")
	card, err := client.Checkpoints.File(ctx, "r1", "step-400", &CheckpointFileQuery{Path: Ptr("README.md")})
	must(err)
	text, _ := io.ReadAll(card)
	card.Close()
	mustEqual(t, string(text), "# card", "the save's file")
	_, err = client.Evaluation.Compare(ctx, []string{"r1", "r2"})
	must(err)
	comparisons, err := Collect(client.Evaluation.Comparisons.List("r1").All(ctx), 0)
	must(err)
	mustEqual(t, len(comparisons), 2, "comparisons over two pages")
	mustEqual(t, comparisons[1].ID, "c2", "second page")
	pdf, err := client.Evaluation.ProofFile(ctx, "r1", "pdf")
	must(err)
	data, _ := io.ReadAll(pdf)
	pdf.Close()
	mustEqual(t, string(data), "%PDF", "proof file")
	problems, err := client.Flows.Validate(ctx, FlowGraphRequest{Graph: &FlowGraph{Stages: []FlowStage{}, BasePosition: &FlowPosition{}}})
	must(err)
	mustEqual(t, problems[0], "Stage dpo has no data.", "problems")
	_, err = client.Flows.Timeline(ctx, "f1")
	must(err)
	_, err = client.Flows.Reviews.Mine(ctx)
	must(err)
	mustLines(t, resultsRoutes(resultsSeen(api)), []string{
		"GET /checkpoints?runId=r1",
		"GET /checkpoints/r1/saves/step-400/download?variant=merged",
		"PUT /checkpoints/r1/saves/step-400/pin",
		"POST /checkpoints/r1/saves/step-400/model",
		"GET /checkpoints/r1/saves/step-400/file?path=README.md",
		"GET /experiments/compare?run_ids=r1&run_ids=r2",
		"GET /runs/comparisons?page=1&runId=r1",
		"GET /runs/comparisons?page=2&runId=r1",
		"GET /runs/r1/proof/report/pdf",
		"POST /flows/check",
		"GET /flows/f1/timeline",
		"GET /flows/reviews/mine",
	})
	mustSameJSON(t, api.callsTo("/saves/step-400/model")[0].body, `{"name":"support-v3"}`)
}

func TestResultsWaitForAnExportAPushAScoringAndATryout(t *testing.T) {
	_, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/checkpoints/r1/saves/step-400/exports": {
			okAnswer(map[string]any{"exports": []any{map[string]any{"id": "x1", "status": "converting"}}}),
			okAnswer(map[string]any{"exports": []any{map[string]any{"id": "x1", "status": "completed"}}}),
		},
		"GET /api/checkpoints/r1/hub/pushes/p1": {
			okAnswer(map[string]any{"id": "p1", "status": "uploading"}),
			okAnswer(map[string]any{"id": "p1", "status": "failed", "failureCode": "HUB_DENIED"}),
		},
		"GET /api/runs/comparison-scorings/c1": {
			okAnswer(map[string]any{"id": "c1", "status": "running"}),
			okAnswer(map[string]any{"id": "c1", "status": "released"}),
		},
		"GET /api/checkpoints/r1/tryouts": {
			okAnswer(map[string]any{"tryouts": []any{map[string]any{"id": "t1", "status": "running"}}}),
			okAnswer(map[string]any{"tryouts": []any{map[string]any{"id": "t1", "status": "completed", "answers": []any{}}}}),
		},
	})
	ctx := context.Background()
	var seen []string
	export, err := client.Checkpoints.Exports.WaitFor(ctx, "r1", "step-400", "x1", &ExportWaitOptions{
		PollInterval: fastPoll, MaxPollInterval: fastMaxPoll,
		OnUpdate: func(export *ModelExportView) { seen = append(seen, export.Status) },
	})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, export.Status, "completed", "export")
	mustEqual(t, len(seen), 2, "states read")

	_, err = client.Checkpoints.Hub.WaitFor(ctx, "r1", "p1", &HubPushWaitOptions{PollInterval: fastPoll, MaxPollInterval: fastMaxPoll})
	var unexpected *UnexpectedStatusError
	if !errors.As(err, &unexpected) {
		t.Fatalf("a failed push: %T %v", err, err)
	}
	mustEqual(t, unexpected.ObjectStatus, "failed", "push status")
	mustEqual(t, unexpected.Object.(*HubPushView).FailureCode, "HUB_DENIED", "push carried")

	scoring, err := client.Evaluation.Scorings.WaitFor(ctx, "c1", &ScoringWaitOptions{Until: []string{"terminal"},
		PollInterval: fastPoll, MaxPollInterval: fastMaxPoll})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, scoring.Status, "released", "scoring waited for any end")

	tryout, err := client.Checkpoints.Tryouts.WaitFor(ctx, "r1", "t1", &TryoutWaitOptions{
		UntilFunc:    func(tryout *CheckpointTryoutView) bool { return tryout.Status == "completed" },
		PollInterval: fastPoll, MaxPollInterval: fastMaxPoll})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, tryout.Status, "completed", "try-out")

	var missing *NotFoundError
	if _, err := client.Checkpoints.Tryouts.WaitFor(ctx, "r1", "t9", &TryoutWaitOptions{PollInterval: fastPoll}); !errors.As(err, &missing) {
		t.Fatalf("an unknown try-out: %T %v", err, err)
	}
}

func TestCheckpointsDeleteAsksAgainOnlyWithConfirm(t *testing.T) {
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"DELETE /api/checkpoints/r1/saves/step-400": {okAnswer(map[string]any{})},
	})
	ctx := context.Background()
	if _, err := client.Checkpoints.Delete(ctx, "r1", "step-400", false); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Checkpoints.Delete(ctx, "r1", "step-400", true); err != nil {
		t.Fatal(err)
	}
	mustLines(t, resultsRoutes(resultsSeen(api)), []string{
		"DELETE /checkpoints/r1/saves/step-400",
		"DELETE /checkpoints/r1/saves/step-400?confirm=true",
	})
}
