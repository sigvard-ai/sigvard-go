package sigvard

// TrainResult is every object Recipes.Train made or read on its way, and the launched run (a Runs.WaitFor away from
// done).
type TrainResult struct {
	// Dataset is the dataset trained on, ready.
	Dataset *DatasetView
	// Model is the organization's model.
	Model *ModelView
	// Starter is the model's starter settings; their parameter choices went with the requirements and the draft.
	Starter *TrainingConfigurationResult
	// Requirements are the requirements the draft adopted, ready.
	Requirements *RequirementViewModel
	// Draft is the draft as launched.
	Draft *RunDraftView
	// Offers is the whole ranking PickOffer chose from.
	Offers *CustomerRankedOffersView
	// Offer is the offer the caller picked.
	Offer *CustomerRankedOfferView
	// Cost is what the run is planned to cost and take on that offer; the launch carried these figures.
	Cost *OfferCostView
	// Run is the launched run and the Idempotency-Key of its launch.
	Run *LaunchedRun
}
