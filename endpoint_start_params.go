package sigvard

// StartEndpointParams is what Inference.Endpoints.Start needs: the offer it rents, which the caller picks.
type StartEndpointParams struct {
	// OfferID is the offer's id from Inference.Endpoints.Offers. Required: the SDK never picks a machine by itself.
	OfferID string
}
