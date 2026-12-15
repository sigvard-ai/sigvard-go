package sigvard

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// The methods of client.Recipes, the Go form of the TypeScript SDK's
// RecipesResource: a few hand-written compositions of the steps for the common paths, each with every spending limit
// required and every intermediate object answered. They keep no state of their own: if the process dies, what they
// made is on the platform and the next call reads it.

// Train trains a model on data: it uploads the dataset (or reuses one) and waits until it is read, reads the model's
// starter settings and takes them unless params.Configuration is given, asks the requirements with the starter's
// parameter choices and waits for them, writes the caller's draft (the draft is shared with the Tuning wizard)
// and adopts the requirements, ranks the offers on the requirements' resource plan, lets params.PickOffer
// choose, prices the run on the offer chosen (Planner.Cost), and launches with that plan's figures, so a plan that costs
// more than params.SpendCapUsd is refused (RUN_PLAN_OVER_SPEND_CAP) before anything is rented.
//
// The launch rents a machine and spends money, up to params.SpendCapUsd and for at most params.MaxDurationMinutes. A
// call without the data, the model, PickOffer or one of the limits is refused with an *InvalidRequestError before
// anything is sent; when PickOffer picks nothing, Train answers an *InvalidRequestError and launches nothing. It answers
// the launched run and everything on the way; follow it with Runs.WaitFor(ctx, result.Run.ID, nil). opts apply to every
// call of the recipe; an Idempotency-Key given goes with the launch only.
func (s *RecipesService) Train(ctx context.Context, params TrainParams, opts ...RequestOption) (*TrainResult, error) {
	if err := trainRequire(params); err != nil {
		return nil, err
	}
	c := s.client
	result := &TrainResult{}

	datasetID := params.DatasetID
	if params.Upload != nil {
		uploaded, err := c.Datasets.Upload(ctx, *params.Upload, opts...)
		if err != nil {
			return nil, err
		}
		datasetID = uploaded.ID
	}
	dataset, err := recipeWait(ctx, params.WaitTimeout, func(ctx context.Context) (*DatasetView, error) {
		return c.Datasets.WaitFor(ctx, datasetID, nil)
	})
	if err != nil {
		return nil, err
	}
	result.Dataset = dataset
	if result.Model, err = c.Models.Get(ctx, params.Model, opts...); err != nil {
		return nil, err
	}

	// The starter is read even when the caller names the settings: the requirements are refused
	// (REQUIREMENTS_SETTINGS_INVALID) without the parameter choices it answers.
	if result.Starter, err = c.Planner.Starter(ctx, params.Model, opts...); err != nil {
		return nil, err
	}
	configuration := params.Configuration
	if configuration == nil {
		configuration = result.Starter.Configuration
	}
	choices := result.Starter.ParameterChoices

	asked, err := c.Planner.Requirements.Request(ctx, dataset.ID, result.Model.ID,
		AskRequirementsParams{Config: configuration, EditedFields: []string{}, Choices: choices}, opts...)
	if err != nil {
		return nil, err
	}
	result.Requirements, err = recipeWait(ctx, params.WaitTimeout, func(ctx context.Context) (*RequirementViewModel, error) {
		return c.Planner.Requirements.WaitFor(ctx, asked.ID, nil)
	})
	if err != nil {
		return nil, err
	}

	changes := EditRunDraftRequest{HfRepoID: Ptr(params.Model), DatasetID: Ptr(dataset.ID), Config: configuration,
		EditedFields: []string{}, Choices: choices}
	if params.Name != "" {
		changes.Name = Ptr(params.Name)
	}
	written, err := c.Runs.Draft.Update(ctx, changes, nil, opts...)
	if err != nil {
		return nil, err
	}
	if result.Draft, err = c.Runs.Draft.AdoptRequirements(ctx, result.Requirements.ID, written, opts...); err != nil {
		return nil, err
	}

	// Step 1 of the resource plan, which the ranking completes for each machine; the requirements hold it.
	rank, err := trainRankRequest(params.Model, dataset.ID, result.Requirements, result.Draft)
	if err != nil {
		return nil, err
	}
	if result.Offers, err = c.Planner.Offers(ctx, rank, opts...); err != nil {
		return nil, err
	}
	ranked := result.Offers.Offers
	picked, err := params.PickOffer(ranked, result.Offers)
	if err != nil {
		return nil, fmt.Errorf("sigvard: PickOffer failed, nothing was launched: %w", err)
	}
	for i := range ranked {
		if picked != "" && ranked[i].Offer != nil && ranked[i].Offer.ID == picked {
			result.Offer = &ranked[i]
			break
		}
	}
	if result.Offer == nil {
		return nil, invalid("PickOffer chose none of the offers: nothing was launched.")
	}
	offer := result.Offer

	// The plan's figures on the chosen machine: with them the launch checks the cap against the plan before it rents.
	estimate := EstimateOfferCostRequest{Model: Ptr(params.Model), DatasetID: Ptr(dataset.ID), Config: result.Draft.Config,
		OfferID: Ptr(offer.Offer.ID)}
	if positive(offer.RequiredDiskBytes) {
		estimate.DiskBytes = offer.RequiredDiskBytes
	}
	if positive(offer.EnvironmentDownloadBytes) {
		estimate.EnvironmentDownloadBytes = offer.EnvironmentDownloadBytes
	}
	if result.Cost, err = c.Planner.Cost(ctx, estimate, opts...); err != nil {
		return nil, err
	}

	queue, err := trainQueue(result.Cost, offer, params.Launch)
	if err != nil {
		return nil, err
	}
	result.Run, err = c.Runs.Launch(ctx, result.Draft.ID, LaunchParams{OfferID: offer.Offer.ID, SpendCapUsd: params.SpendCapUsd,
		MaxDurationMinutes: params.MaxDurationMinutes, DraftStamp: result.Draft.Stamp, Queue: queue}, opts...)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// trainRequire refuses a Train call without the data, the model, PickOffer or a limit, before anything is sent.
func trainRequire(params TrainParams) error {
	if params.DatasetID != "" && params.Upload != nil {
		return invalid("Give DatasetID or Upload, not both.")
	}
	var missing []string
	for _, field := range []struct {
		name  string
		given bool
	}{
		{"DatasetID or Upload", params.DatasetID != "" || params.Upload != nil},
		{"Model", params.Model != ""},
		{"PickOffer", params.PickOffer != nil},
		{"SpendCapUsd", params.SpendCapUsd != 0},
		{"MaxDurationMinutes", params.MaxDurationMinutes != 0},
	} {
		if !field.given {
			missing = append(missing, field.name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return invalid("Give " + strings.Join(missing, ", ") + ": a call that spends money names it.")
}

// recipeWait runs one wait of a recipe within its own timeout, when one is given.
func recipeWait[T any](ctx context.Context, timeout time.Duration, wait func(context.Context) (T, error)) (T, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	return wait(ctx)
}

// trainRankRequest answers the ranking of the machines on the requirements' resource plan and settled settings: without
// a plan the market cannot rank, so nothing is launched.
func trainRankRequest(model, datasetID string, requirements *RequirementViewModel, draft *RunDraftView) (RankOffersRequest, error) {
	var preparation struct {
		Plan *MachinesTrainingStepOnePlan `json:"plan"`
		Core *struct {
			Configuration *MachinesRunConfig `json:"configuration"`
		} `json:"core"`
	}
	if len(requirements.Preparation) > 0 {
		if err := json.Unmarshal(requirements.Preparation, &preparation); err != nil {
			return RankOffersRequest{}, invalid(fmt.Sprintf("The requirements %s hold a resource plan that could not be read: nothing was launched. %v",
				requirements.ID, err))
		}
	}
	if preparation.Plan == nil {
		return RankOffersRequest{}, invalid(fmt.Sprintf("The requirements %s hold no resource plan to rank the machines on: nothing was launched.",
			requirements.ID))
	}
	request := RankOffersRequest{RepoID: Ptr(model), DatasetID: Ptr(datasetID), Plan: preparation.Plan}
	if preparation.Core != nil && preparation.Core.Configuration != nil {
		request.Config = preparation.Core.Configuration
	} else if draft.Config != nil {
		var config MachinesRunConfig
		if err := recipeConvert(draft.Config, &config); err != nil {
			return RankOffersRequest{}, err
		}
		request.Config = &config
	}
	return request, nil
}

// trainQueue answers the queue request of the launch: the plan's figures on the offer (the wizard sends the same), the
// offer's disk, then every field the caller set in launch over them.
func trainQueue(cost *OfferCostView, offer *CustomerRankedOfferView, launch QueueRunRequest) (QueueRunRequest, error) {
	var queue QueueRunRequest
	if cost.Known {
		queue.PlannedCost = cost.Cost
		if positive(cost.PlannedSeconds) {
			queue.PlannedSeconds = cost.PlannedSeconds
		}
		queue.PlannedTime = cost.PlannedTime
	}
	if cost.Setup != nil {
		queue.PlannedSetupCost = cost.Setup.Cost
		queue.PlannedSetupSeconds = cost.Setup.Seconds
	}
	if cost.Transfer != nil {
		queue.PlannedTransferCost = Ptr(cost.Transfer.Cost)
	}
	if positive(offer.RequiredDiskBytes) {
		queue.DiskBytes = offer.RequiredDiskBytes
	}
	// Every field of QueueRunRequest is left out when unset, so the caller's fields decode over the plan's.
	if err := recipeConvert(launch, &queue); err != nil {
		return QueueRunRequest{}, err
	}
	return queue, nil
}

// recipeConvert writes from as JSON over into.
func recipeConvert(from, into any) error {
	data, err := json.Marshal(from)
	if err == nil {
		err = json.Unmarshal(data, into)
	}
	if err != nil {
		return invalid("The recipe could not carry its settings over: " + err.Error())
	}
	return nil
}
