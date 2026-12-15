package sigvard

import (
	"context"
	"encoding/json"
	"slices"
)

// List answers every endpoint of the organization.
func (s *EndpointsService) List(ctx context.Context, opts ...RequestOption) ([]DeployView, error) {
	return s.client.Raw.ListDeploys(ctx, opts...)
}

// Pulses answers the last hour of every endpoint at a glance: requests a minute, errors, time to the first token.
func (s *EndpointsService) Pulses(ctx context.Context, opts ...RequestOption) ([]DeployPulseView, error) {
	return s.client.Raw.ListDeployPulses(ctx, opts...)
}

// Get answers one endpoint as it is now.
func (s *EndpointsService) Get(ctx context.Context, endpointID string, opts ...RequestOption) (*DeployView, error) {
	return s.client.Raw.GetDeploy(ctx, GetDeployParams{DeployID: endpointID}, opts...)
}

// Create makes an endpoint for a run's saves (the first is its own model) and answers its id. Nothing is rented until
// Start.
func (s *EndpointsService) Create(ctx context.Context, params CreateDeployRequest, opts ...RequestOption) (string, error) {
	return s.client.Raw.CreateDeploy(ctx, CreateDeployParams{Body: &params}, opts...)
}

// Offers answers the machines the endpoint may start on, priced, each marked whether the endpoint fits it. query may
// be nil.
func (s *EndpointsService) Offers(ctx context.Context, endpointID string, query *EndpointOffersQuery, opts ...RequestOption) (*EndpointOffers, error) {
	params := GetDeployOffersParams{DeployID: endpointID}
	if query != nil && query.Refresh {
		params.Refresh = Ptr(true)
	}
	raw, err := s.client.Raw.GetDeployOffers(ctx, params, opts...)
	if err != nil {
		return nil, err
	}
	var offers EndpointOffers
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &offers); err != nil {
			return nil, &ServerError{&ErrorInfo{Message: "The offers came in another shape.", OperationID: "GetDeployOffers", Cause: err}}
		}
	}
	return &offers, nil
}

// Start starts the endpoint on the offer the caller picked. This rents a machine and spends money until the endpoint
// stops (by Stop, or by itself after its idle time). It is refused without an OfferID, and never tried again on a
// lost answer (the error's MayHaveApplied says so): read the endpoint before trying again. Follow it with WaitFor.
func (s *EndpointsService) Start(ctx context.Context, endpointID string, params StartEndpointParams, opts ...RequestOption) error {
	if params.OfferID == "" {
		return invalidFor("StartDeploy", "Starting an endpoint rents a machine: give the OfferID you picked from Inference.Endpoints.Offers.")
	}
	return s.client.Raw.StartDeploy(ctx, StartDeployParams{DeployID: endpointID, Body: &StartDeployRequest{OfferID: Ptr(params.OfferID)}}, opts...)
}

// Stop stops the endpoint and gives its machine back; it keeps its keys and settings for the next start.
func (s *EndpointsService) Stop(ctx context.Context, endpointID string, opts ...RequestOption) error {
	return s.client.Raw.StopDeploy(ctx, StopDeployParams{DeployID: endpointID}, opts...)
}

// Restart starts the endpoint again on another card, chosen from its last one (no pricier, no less memory, the same
// GPU first): a serving endpoint drains its calls and starts again once its machine is given back; a stopped or failed
// one starts at once. This rents a machine and spends money, as Start does.
func (s *EndpointsService) Restart(ctx context.Context, endpointID string, opts ...RequestOption) error {
	return s.client.Raw.RestartDeploy(ctx, RestartDeployParams{DeployID: endpointID}, opts...)
}

// Update changes the endpoint's settings, such as IdleStopMinutes (how long it may stay idle before it stops itself).
func (s *EndpointsService) Update(ctx context.Context, endpointID string, settings DeploySettingsRequest, opts ...RequestOption) error {
	return s.client.Raw.ChangeDeploySettings(ctx, ChangeDeploySettingsParams{DeployID: endpointID, Body: &settings}, opts...)
}

// SwapAdapter swaps the adapter the endpoint serves for another save of its run.
func (s *EndpointsService) SwapAdapter(ctx context.Context, endpointID string, checkpoint CheckpointRequest, opts ...RequestOption) error {
	return s.client.Raw.SwapDeployAdapter(ctx, SwapDeployAdapterParams{DeployID: endpointID, Body: &checkpoint}, opts...)
}

// Delete deletes the endpoint.
func (s *EndpointsService) Delete(ctx context.Context, endpointID string, opts ...RequestOption) error {
	return s.client.Raw.DeleteDeploy(ctx, DeleteDeployParams{DeployID: endpointID}, opts...)
}

// WaitFor waits until the endpoint reaches what options asks (Running by default) and answers it; it answers an
// *UnexpectedStatusError carrying the endpoint when it ends Failed instead, a *TimeoutError at the context's deadline.
// It follows the endpoint's live topic and reads the endpoint on every push, or polls where the topic cannot be
// followed. Ending the wait never stops the endpoint: a running endpoint keeps its machine, and its cost, until Stop.
func (s *EndpointsService) WaitFor(ctx context.Context, endpointID string, options *EndpointWaitOptions) (*DeployView, error) {
	var wait EndpointWaitOptions
	if options != nil {
		wait = *options
	}
	done := func(endpoint *DeployView) bool {
		switch {
		case endpoint == nil:
			return false
		case wait.UntilFunc != nil:
			return wait.UntilFunc(endpoint)
		case wait.UntilTerminal:
			return IsEndpointSettled(endpoint.Status)
		case len(wait.Until) > 0:
			return slices.Contains(wait.Until, EndpointStatus(endpoint.Status))
		}
		return EndpointStatus(endpoint.Status) == EndpointRunning
	}
	return WaitFor(ctx, WaitSpec[*DeployView]{
		Read: func(ctx context.Context) (*DeployView, error) {
			return s.Get(ctx, endpointID)
		},
		Done: done,
		Ended: func(endpoint *DeployView) bool {
			return endpoint != nil && EndpointStatus(endpoint.Status) == EndpointFailed
		},
		Status: func(endpoint *DeployView) string {
			if endpoint == nil {
				return ""
			}
			return endpoint.Status
		},
		Describe:        "endpoint " + endpointID,
		OnUpdate:        wait.OnUpdate,
		Subscribe:       s.client.topicChanges(TopicDeployProvisioning.Pattern, endpointID),
		MaxPollInterval: wait.MaxPollInterval,
	})
}
