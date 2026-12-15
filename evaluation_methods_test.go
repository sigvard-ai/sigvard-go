package sigvard

import (
	"context"
	"io"
	"testing"
)

// The evaluation routes of the Go SDK (roadmap item F50.5): answers, the blind review, compared exports, suites and
// the proof's evidence, each on its route with its arguments.

func TestEvaluationCallsItsRoutes(t *testing.T) {
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/runs/r1/answers":              {okAnswer(map[string]any{})},
		"PUT /api/runs/r1/answers/rating":       {okAnswer(nil)},
		"GET /api/runs/r1/answers/blind":        {okAnswer([]any{})},
		"PUT /api/runs/r1/answers/blind/rating": {okAnswer(nil)},
		"POST /api/runs/r1/answers/blind/close": {okAnswer(nil)},
		"POST /api/runs/saves/compare":          {okAnswer(map[string]any{})},
		"GET /api/experiments/export/metrics":   {fileAnswerWith("text/csv", "run,step\n")},
		"GET /api/flows/suites":                 {okAnswer([]any{map[string]any{"id": "mmlu"}})},
		"PUT /api/flows/suites/s1":              {okAnswer(map[string]any{"id": "s1"})},
		"GET /api/runs/r1/proof/evidence":       {okAnswer(map[string]any{})},
	})
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := client.Evaluation.Answers(ctx, "r1")
	must(err)
	must(client.Evaluation.RateAnswer(ctx, "r1", RateAnswerRequest{}))
	_, err = client.Evaluation.Blind.List(ctx, "r1")
	must(err)
	must(client.Evaluation.Blind.Rate(ctx, "r1", RateBlindAnswerRequest{}))
	must(client.Evaluation.Blind.Close(ctx, "r1"))
	_, err = client.Evaluation.CompareSaves(ctx, CompareSavesRequest{})
	must(err)
	csv, err := client.Evaluation.ComparedMetrics(ctx, []string{"r1", "r2"}, "wide")
	must(err)
	text, _ := io.ReadAll(csv)
	csv.Close()
	mustEqual(t, string(text), "run,step\n", "compared metrics")
	suites, err := client.Evaluation.Suites.List(ctx)
	must(err)
	mustEqual(t, suites[0].ID, "mmlu", "suite")
	_, err = client.Evaluation.Suites.Revise(ctx, "s1", EvaluationSuiteRequest{})
	must(err)
	_, err = client.Evaluation.ProofEvidence(ctx, "r1", &ProofEvidenceQuery{Function: Ptr("accuracy"), Page: Ptr(2)})
	must(err)
	mustLines(t, resultsRoutes(resultsSeen(api)), []string{
		"GET /runs/r1/answers",
		"PUT /runs/r1/answers/rating",
		"GET /runs/r1/answers/blind",
		"PUT /runs/r1/answers/blind/rating",
		"POST /runs/r1/answers/blind/close",
		"POST /runs/saves/compare",
		"GET /experiments/export/metrics?layout=wide&run_ids=r1&run_ids=r2",
		"GET /flows/suites",
		"PUT /flows/suites/s1",
		"GET /runs/r1/proof/evidence?function=accuracy&page=2",
	})
}
