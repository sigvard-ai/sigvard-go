package inference

import (
	"context"
	"net/http"
)

// ModelsService is client.Models: GET /models on the endpoint.
type ModelsService struct {
	transport *transport
}

// List answers the names the endpoint serves (its own and its saves'), each a value Model takes. A read: tried again
// on a rate limit, a 5xx and a lost connection.
func (s *ModelsService) List(ctx context.Context, opts ...RequestOption) (*ModelList, error) {
	var out ModelList
	err := s.transport.json(ctx, request{method: http.MethodGet, path: "/models", operationID: "ListModels"}, retryRead, opts, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
