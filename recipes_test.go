package sigvard

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// The Go form of the recipes part of the TypeScript SDK's test/flowsAndRecipes.test.ts (roadmap item F50.5).

var recipePreparation = map[string]any{
	"plan": map[string]any{"planHash": "p1", "disk": map[string]any{"requiredBytes": 9}},
	"core": map[string]any{"configuration": map[string]any{"epochs": 1, "batchSize": 4, "method": "lora"}},
}

func recipeRoutes() map[string][]fakeAnswer {
	return map[string][]fakeAnswer{
		"GET /api/datasets/ds1":     {okAnswer(map[string]any{"id": "ds1", "status": 0})},
		"GET /api/models/by-repo":   {okAnswer(map[string]any{"id": "m1", "repoId": "Qwen/Qwen3-1.7B"})},
		"GET /api/planner/starter":  {okAnswer(map[string]any{"configuration": map[string]any{"epochs": 1}, "parameterChoices": map[string]any{"profile": "starter"}})},
		"POST /api/ds1/m1":          {okAnswer(map[string]any{"id": "rq1", "status": "Waiting", "datasetId": "ds1", "modelId": "m1"})},
		"GET /api/requirements/rq1": {okAnswer(map[string]any{"id": "rq1", "status": "Ready", "preparation": recipePreparation})},
		"POST /api/runs/draft":      {okAnswer(map[string]any{"id": "d1", "version": 3, "stamp": "s3"})},
		"PUT /api/runs/d1/draft":    {okAnswer(map[string]any{"id": "d1", "version": 4, "stamp": "s4"})},
		"POST /api/runs/d1/draft/requirements": {okAnswer(map[string]any{"id": "d1", "version": 5, "stamp": "s5",
			"config": map[string]any{"epochs": 1, "batchSize": 4}})},
		"POST /api/gpu/offers": {okAnswer(map[string]any{"offers": []any{
			map[string]any{"offer": map[string]any{"id": "o1", "pricePerHour": 2}, "feasible": false, "recommended": false},
			map[string]any{"offer": map[string]any{"id": "o2", "pricePerHour": 1}, "feasible": true, "recommended": true,
				"requiredDiskBytes": 80_000_000_000},
		}})},
		"POST /api/planner/offer-cost": {okAnswer(map[string]any{
			"known": true, "cost": 4.2, "plannedSeconds": 3600, "plannedTime": map[string]any{"trainingSeconds": 3300},
			"setup": map[string]any{"cost": 0.3, "seconds": 300}, "transfer": map[string]any{"cost": 0.1},
		})},
		"POST /api/runs/d1/queue": {okAnswer(nil)},
	}
}

// recipePickID picks the offer with the given ID.
func recipePickID(id string) PickOffer {
	return func([]CustomerRankedOfferView, *CustomerRankedOffersView) (string, error) { return id, nil }
}

// recipeBody answers the JSON body of a call as a map.
func recipeBody(t *testing.T, call fakeCall) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(call.body, &body); err != nil {
		t.Fatalf("body %q: %v", call.body, err)
	}
	return body
}

// recipeAPICalls answers the calls made to the API, without those of the live channel.
func recipeAPICalls(api *fakeAPI) []fakeCall {
	var calls []fakeCall
	for _, call := range api.allCalls() {
		if strings.HasPrefix(call.path, "/api/") {
			calls = append(calls, call)
		}
	}
	return calls
}

// recipeJSON answers a value as compact JSON with sorted keys.
func recipeJSON(t *testing.T, value any) string {
	t.Helper()
	return runsCanonicalJSON(t, runsMarshal(t, value))
}

func TestRecipesTrainGoesFromTheDataToARunLaunchedOnThePickedOfferWithItsLimits(t *testing.T) {
	api, _, client := runsClient(t, recipeRoutes())
	result, err := client.Recipes.Train(testContext(t), TrainParams{
		DatasetID: "ds1",
		Model:     "Qwen/Qwen3-1.7B",
		PickOffer: func(offers []CustomerRankedOfferView, _ *CustomerRankedOffersView) (string, error) {
			for _, row := range offers {
				if row.Feasible && row.Recommended {
					return row.Offer.ID, nil
				}
			}
			return "", nil
		},
		SpendCapUsd:        15,
		MaxDurationMinutes: 120,
		Name:               "support-v3",
		WaitTimeout:        5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, result.Run.ID, "d1", "run")
	mustEqual(t, result.Offer.Offer.ID, "o2", "offer")
	mustEqual(t, result.Requirements.Status, RequirementsStatusReady, "requirements")
	mustEqual(t, *result.Cost.Cost, 4.2, "cost")
	mustEqual(t, result.Draft.Stamp, "s5", "draft")

	calls := recipeAPICalls(api)
	var lines []string
	for _, call := range calls {
		lines = append(lines, call.method+" "+strings.TrimPrefix(call.path, "/api"))
	}
	mustEqual(t, strings.Join(lines, "\n"), strings.Join([]string{
		"GET /datasets/ds1",
		"GET /models/by-repo",
		"GET /planner/starter",
		"POST /ds1/m1",
		"GET /requirements/rq1",
		"POST /runs/draft",
		"PUT /runs/d1/draft",
		"POST /runs/d1/draft/requirements",
		"POST /gpu/offers",
		"POST /planner/offer-cost",
		"POST /runs/d1/queue",
	}, "\n"), "calls")

	queue := calls[len(calls)-1]
	mustEqual(t, runsCanonicalJSON(t, queue.body), recipeJSON(t, map[string]any{
		"offerId": "o2", "spendCapUsd": 15, "maxDurationMinutes": 120, "draftStamp": "s5",
		"plannedCost": 4.2, "plannedSeconds": 3600, "plannedTime": PlannedTimeView{TrainingSeconds: Ptr(3300.0)},
		"plannedSetupCost": 0.3, "plannedSetupSeconds": 300, "plannedTransferCost": 0.1, "diskBytes": 80_000_000_000,
	}), "launch body")
	mustEqual(t, queue.header.Get("Idempotency-Key"), result.Run.IdempotencyKey, "idempotency key")

	// The requirements and the draft carry the starter's parameter choices: without them the server answers
	// REQUIREMENTS_SETTINGS_INVALID.
	asked := recipeBody(t, calls[3])
	mustEqual(t, asked["choices"].(map[string]any)["profile"], any("starter"), "requirements choices")
	mustEqual(t, recipeJSON(t, asked["editedFields"]), `[]`, "requirements edited fields")
	mustEqual(t, asked["config"].(map[string]any)["epochs"], any(1.0), "requirements settings")
	draft := recipeBody(t, calls[6])
	mustEqual(t, draft["choices"].(map[string]any)["profile"], any("starter"), "draft choices")
	mustEqual(t, recipeJSON(t, draft["editedFields"]), `[]`, "draft edited fields")
	mustEqual(t, draft["name"], any("support-v3"), "draft name")
	mustEqual(t, draft["hfRepoId"], any("Qwen/Qwen3-1.7B"), "draft model")
	mustEqual(t, draft["datasetId"], any("ds1"), "draft dataset")
	mustEqual(t, draft["baseVersion"], any(3.0), "draft base version")
	mustEqual(t, runsCanonicalJSON(t, calls[7].body), `{"baseVersion":4,"requirementsId":"rq1"}`, "adoption")

	// The ranking gets the requirements' step 1 plan and settled settings: without a plan the market answers
	// ESTIMATOR_UNAVAILABLE.
	rank := recipeBody(t, calls[8])
	mustEqual(t, recipeJSON(t, rank["plan"]), recipeJSON(t, recipePreparation["plan"]), "plan")
	config := rank["config"].(map[string]any)
	mustEqual(t, config["batchSize"], any(4.0), "settled batch size")
	mustEqual(t, config["method"], any("lora"), "settled method")
	mustEqual(t, rank["repoId"], any("Qwen/Qwen3-1.7B"), "ranked model")
	mustEqual(t, rank["datasetId"], any("ds1"), "ranked dataset")

	cost := recipeBody(t, calls[9])
	mustEqual(t, cost["offerId"], any("o2"), "priced offer")
	mustEqual(t, cost["diskBytes"], any(80_000_000_000.0), "priced disk")
	mustEqual(t, cost["config"].(map[string]any)["batchSize"], any(4.0), "priced settings are the draft's")
}

func TestRecipesTrainUploadsTheDataWhenGivenAFileAndRefusesAFileBesideAnID(t *testing.T) {
	routes := recipeRoutes()
	routes["POST /api/datasets/uploads"] = []fakeAnswer{okAnswer(map[string]any{"datasetId": "ds1", "uploadId": "u1",
		"partBytes": 1024, "partCount": 1, "revision": nil})}
	routes["PUT /api/datasets/uploads/ds1/parts/1"] = []fakeAnswer{okAnswer(nil)}
	routes["POST /api/datasets/uploads/ds1/complete"] = []fakeAnswer{okAnswer(map[string]any{"id": "ds1", "status": 1})}
	api, _, client := runsClient(t, routes)
	upload := &DatasetUploadParams{File: File{Name: "chat.jsonl", Reader: strings.NewReader("{}")}}
	result, err := client.Recipes.Train(testContext(t), TrainParams{Upload: upload, Model: "Qwen/Qwen3-1.7B",
		PickOffer: recipePickID("o2"), SpendCapUsd: 15, MaxDurationMinutes: 120})
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, result.Dataset.ID, "ds1", "the uploaded dataset")
	mustLen(t, api.callsTo("/datasets/uploads/ds1/complete"), 1, "completions")
	mustLen(t, api.callsTo("/runs/d1/queue"), 1, "launches")

	before := len(api.allCalls())
	_, err = client.Recipes.Train(testContext(t), TrainParams{DatasetID: "ds1", Upload: upload,
		Model: "Qwen/Qwen3-1.7B", PickOffer: recipePickID("o2"), SpendCapUsd: 15, MaxDurationMinutes: 120})
	var invalidRequest *InvalidRequestError
	if !errors.As(err, &invalidRequest) || !strings.Contains(err.Error(), "not both") {
		t.Fatalf("want both refused, got %v", err)
	}
	mustEqual(t, len(api.allCalls()), before, "calls made for a refused call")
}

func TestRecipesTrainSendsNoPlannedCostTheEstimateCouldNotTellAndRanksNothingWithoutAPlan(t *testing.T) {
	unknown := recipeRoutes()
	unknown["POST /api/planner/offer-cost"] = []fakeAnswer{okAnswer(map[string]any{"known": false, "cost": nil, "setup": nil, "transfer": nil})}
	first, _, client := runsClient(t, unknown)
	if _, err := client.Recipes.Train(testContext(t), TrainParams{DatasetID: "ds1", Model: "Qwen/Qwen3-1.7B",
		PickOffer: recipePickID("o2"), SpendCapUsd: 15, MaxDurationMinutes: 120,
		Launch: QueueRunRequest{StopOnStall: Ptr(true), DiskBytes: Ptr(int64(90))}}); err != nil {
		t.Fatal(err)
	}
	calls := recipeAPICalls(first)
	mustEqual(t, runsCanonicalJSON(t, calls[len(calls)-1].body),
		`{"diskBytes":90,"draftStamp":"s5","maxDurationMinutes":120,"offerId":"o2","spendCapUsd":15,"stopOnStall":true}`,
		"launch body: the caller's fields over the plan's")

	noPlan := recipeRoutes()
	noPlan["GET /api/requirements/rq1"] = []fakeAnswer{okAnswer(map[string]any{"id": "rq1", "status": "Ready", "preparation": nil})}
	second, _, client2 := runsClient(t, noPlan)
	_, err := client2.Recipes.Train(testContext(t), TrainParams{DatasetID: "ds1", Model: "Qwen/Qwen3-1.7B",
		PickOffer: recipePickID("o2"), SpendCapUsd: 15, MaxDurationMinutes: 120})
	var invalidRequest *InvalidRequestError
	if !errors.As(err, &invalidRequest) || !strings.Contains(err.Error(), "no resource plan") {
		t.Fatalf("want no resource plan, got %v", err)
	}
	if len(second.callsTo("/gpu/offers"))+len(second.callsTo("/queue")) != 0 {
		t.Fatal("ranked or launched without a plan")
	}
}

func TestRecipesTrainLaunchesNothingWhenNothingIsPickedAndStartsNothingWithoutTheLimits(t *testing.T) {
	api, _, client := runsClient(t, recipeRoutes())
	ctx := testContext(t)
	var invalidRequest *InvalidRequestError
	for _, pick := range []PickOffer{recipePickID(""), recipePickID("o9")} {
		_, err := client.Recipes.Train(ctx, TrainParams{DatasetID: "ds1", Model: "Qwen/Qwen3-1.7B", PickOffer: pick,
			SpendCapUsd: 15, MaxDurationMinutes: 120})
		if !errors.As(err, &invalidRequest) || !strings.Contains(err.Error(), "nothing was launched") {
			t.Fatalf("want nothing launched, got %v", err)
		}
	}
	failing := errors.New("no budget today")
	_, err := client.Recipes.Train(ctx, TrainParams{DatasetID: "ds1", Model: "Qwen/Qwen3-1.7B",
		PickOffer:   func([]CustomerRankedOfferView, *CustomerRankedOffersView) (string, error) { return "", failing },
		SpendCapUsd: 15, MaxDurationMinutes: 120})
	if !errors.Is(err, failing) {
		t.Fatalf("want the picker's error, got %v", err)
	}
	if len(api.callsTo("/queue")) != 0 {
		t.Fatal("launched without a pick")
	}

	before := len(api.allCalls())
	_, err = client.Recipes.Train(ctx, TrainParams{DatasetID: "ds1", Model: "Qwen/Qwen3-1.7B", PickOffer: recipePickID("o2"),
		MaxDurationMinutes: 120})
	if !errors.As(err, &invalidRequest) || !strings.Contains(err.Error(), "SpendCapUsd") {
		t.Fatalf("want SpendCapUsd missing, got %v", err)
	}
	_, err = client.Recipes.Train(ctx, TrainParams{DatasetID: "ds1", Model: "Qwen/Qwen3-1.7B", SpendCapUsd: 1, MaxDurationMinutes: 120})
	if !errors.As(err, &invalidRequest) || !strings.Contains(err.Error(), "PickOffer") {
		t.Fatalf("want PickOffer missing, got %v", err)
	}
	_, err = client.Recipes.Train(ctx, TrainParams{Model: "Qwen/Qwen3-1.7B", PickOffer: recipePickID("o2"), SpendCapUsd: 1, MaxDurationMinutes: 1})
	if !errors.As(err, &invalidRequest) || !strings.Contains(err.Error(), "DatasetID or Upload") {
		t.Fatalf("want the data missing, got %v", err)
	}
	mustEqual(t, len(api.allCalls()), before, "calls made without the limits")
}
