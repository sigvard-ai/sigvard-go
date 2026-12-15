package sigvard

import "context"

// The methods of client.Planner, the Go form of the TypeScript SDK's PlannerResource. Nothing here
// rents or spends: the caller picks the offer a launch rents (Runs.Launch). Scopes runs:read and runs:draft.

// Starter answers the starter settings for a model (its Configuration and ParameterChoices), with where each value
// came from.
func (s *PlannerService) Starter(ctx context.Context, hfRepoID string, opts ...RequestOption) (*TrainingConfigurationResult, error) {
	return s.client.Raw.ResolveRunStarter(ctx, ResolveRunStarterParams{HfRepoID: hfRepoID}, opts...)
}

// Configuration resolves settings for a model and a dataset: the values the caller gave, the rest filled, errors and
// warnings.
func (s *PlannerService) Configuration(ctx context.Context, query ResolveConfigurationQuery, opts ...RequestOption) (*TrainingConfigurationResult, error) {
	return s.client.Raw.ResolveRunConfiguration(ctx, ResolveRunConfigurationParams{Body: &query}, opts...)
}

// EstimateVram answers the card memory a training needs.
func (s *PlannerService) EstimateVram(ctx context.Context, request EstimateVramRequest, opts ...RequestOption) (*VramEstimateView, error) {
	return s.client.Raw.EstimateVram(ctx, EstimateVramParams{Body: &request}, opts...)
}

// Prepare answers the whole preparation of a training: the settings, the plan of its first step and the memory
// estimate. Its Measurement takes the dataset measurement as the JSON the requirements kept.
func (s *PlannerService) Prepare(ctx context.Context, request PrepareTrainingRequest, opts ...RequestOption) (*TrainingPreparationView, error) {
	return s.client.Raw.PrepareTraining(ctx, PrepareTrainingParams{Body: &request}, opts...)
}

// Offers answers the machines a training may rent, ranked, each with whether it fits and why not. The caller picks one
// by its offer's ID for Runs.Launch; the SDK never picks a machine by itself.
func (s *PlannerService) Offers(ctx context.Context, request RankOffersRequest, opts ...RequestOption) (*CustomerRankedOffersView, error) {
	return s.client.Raw.RankOffers(ctx, RankOffersParams{Body: &request}, opts...)
}

// EvaluationOffers answers the machines an evaluation may rent.
func (s *PlannerService) EvaluationOffers(ctx context.Context, query RankEvaluationOffersParams, opts ...RequestOption) (*CustomerRankedOffersView, error) {
	return s.client.Raw.RankEvaluationOffers(ctx, query, opts...)
}

// GenerationOffers answers the machines a generation stage may rent.
func (s *PlannerService) GenerationOffers(ctx context.Context, query RankGenerationOffersParams, opts ...RequestOption) (*CustomerRankedOffersView, error) {
	return s.client.Raw.RankGenerationOffers(ctx, query, opts...)
}

// MergeOffers answers the machines a merge may rent.
func (s *PlannerService) MergeOffers(ctx context.Context, query RankMergeOffersParams, opts ...RequestOption) (*CustomerRankedOffersView, error) {
	return s.client.Raw.RankMergeOffers(ctx, query, opts...)
}

// EnvironmentSizes answers the sizes of a training profile's environments, which a machine downloads before it
// trains.
func (s *PlannerService) EnvironmentSizes(ctx context.Context, profile string, opts ...RequestOption) ([]EnvironmentSizeView, error) {
	return s.client.Raw.EnvironmentSizes(ctx, EnvironmentSizesParams{Profile: profile}, opts...)
}

// Cost answers what a training costs, and takes, on one offer.
func (s *PlannerService) Cost(ctx context.Context, request EstimateOfferCostRequest, opts ...RequestOption) (*OfferCostView, error) {
	return s.client.Raw.EstimateOfferCost(ctx, EstimateOfferCostParams{Body: &request}, opts...)
}

// Costs answers what a training costs, and takes, on several offers at once.
func (s *PlannerService) Costs(ctx context.Context, request EstimateOfferCostsRequest, opts ...RequestOption) (*OfferCostsView, error) {
	return s.client.Raw.EstimateOfferCosts(ctx, EstimateOfferCostsParams{Body: &request}, opts...)
}
