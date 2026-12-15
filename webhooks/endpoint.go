package webhooks

// Endpoint is the inference endpoint an endpoint.ready event tells of.
type Endpoint struct {
	ID string `json:"id"`
	// Name is the endpoint's name, as it was named.
	Name string `json:"name"`
	// Status is its status when it happened (running for endpoint.ready).
	Status string `json:"status"`
	// Link is the endpoint's page in the Inference portal.
	Link string `json:"link"`
}
