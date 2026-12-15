package inference

import (
	"context"
	"net/http"
)

// ChatCompletionsService is client.Chat.Completions: POST /chat/completions on the endpoint.
type ChatCompletionsService struct {
	transport *transport
}

// Create asks the endpoint's model for the next message of a chat and answers the whole answer. It is tried again
// only when the host refused it before the model read it (a rate limit, a busy endpoint's 503 with Retry-After),
// never after a lost connection.
func (s *ChatCompletionsService) Create(ctx context.Context, params ChatCompletionCreateParams, opts ...RequestOption) (*ChatCompletion, error) {
	var out ChatCompletion
	err := s.transport.json(ctx, request{method: http.MethodPost, path: "/chat/completions",
		body: chatCompletionBody{params: params}, operationID: "ChatCompletions"}, retryRefusedOnly, opts, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateStream asks the same with "stream": true and answers, once the stream has started, its chunks as they are
// written. A stream is never tried again. Close it when it is no longer read.
func (s *ChatCompletionsService) CreateStream(ctx context.Context, params ChatCompletionCreateParams, opts ...RequestOption) (*Stream[ChatCompletionChunk], error) {
	return stream[ChatCompletionChunk](ctx, s.transport, request{method: http.MethodPost, path: "/chat/completions",
		body: chatCompletionBody{params: params, stream: true}, operationID: "ChatCompletions"}, opts)
}
