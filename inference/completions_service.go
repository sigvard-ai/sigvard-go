package inference

import (
	"context"
	"net/http"
)

// CompletionsService is client.Completions: POST /completions on the endpoint, plain text in and out.
type CompletionsService struct {
	transport *transport
}

// Create asks the endpoint's model to continue a prompt and answers the whole answer. Retried as
// Chat.Completions.Create is.
func (s *CompletionsService) Create(ctx context.Context, params CompletionCreateParams, opts ...RequestOption) (*Completion, error) {
	var out Completion
	err := s.transport.json(ctx, request{method: http.MethodPost, path: "/completions",
		body: completionBody{params: params}, operationID: "Completions"}, retryRefusedOnly, opts, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateStream asks the same with "stream": true and answers, once the stream has started, its chunks. Never tried
// again. Close it when it is no longer read.
func (s *CompletionsService) CreateStream(ctx context.Context, params CompletionCreateParams, opts ...RequestOption) (*Stream[Completion], error) {
	return stream[Completion](ctx, s.transport, request{method: http.MethodPost, path: "/completions",
		body: completionBody{params: params, stream: true}, operationID: "Completions"}, opts)
}
