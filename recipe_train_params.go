package sigvard

import "time"

// TrainParams is what Recipes.Train needs: the data, the model, the machine the caller picks and every
// spending limit, each required, so nothing is uploaded or rented before the limits are named.
type TrainParams struct {
	// DatasetID names a dataset of the organization to reuse. Give it or Upload, not both.
	DatasetID string
	// Upload is a file to upload as a new dataset. Give it or DatasetID, not both.
	Upload *DatasetUploadParams
	// Model is the model by its Hub repository ("Qwen/Qwen3-1.7B"), already among the organization's models
	// (Models.Import). Required.
	Model string
	// Configuration holds the settings; the model's starter settings (Planner.Starter) when nil.
	Configuration *RunConfig
	// PickOffer chooses the offer the run rents. Required.
	PickOffer PickOffer
	// SpendCapUsd is the most the run may cost, in US dollars. Required.
	SpendCapUsd float64
	// MaxDurationMinutes is the run's time limit in minutes. Required.
	MaxDurationMinutes int
	// Name is the run's name. Optional.
	Name string
	// Launch holds the rest of the launch as the API takes it (Fallbacks, the Estimate, StopOnStall, ...); a field set
	// here wins over the plan's figures the recipe fills. Its OfferID, SpendCapUsd, MaxDurationMinutes and DraftStamp
	// are ignored: the recipe gives them.
	Launch QueueRunRequest
	// WaitTimeout is how long each wait of the recipe (the data, the requirements) may take. Zero: no deadline beyond
	// the context's.
	WaitTimeout time.Duration
}
