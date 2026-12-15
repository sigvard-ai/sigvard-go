package sigvard

// EndpointOffersQuery is what Inference.Endpoints.Offers takes.
type EndpointOffersQuery struct {
	// Refresh reads the machines' prices and availability afresh rather than from the last minute's catalogue.
	Refresh bool
}
