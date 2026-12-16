package sigvard

import (
	"context"

	"github.com/sigvard-ai/sigvard-go/inference"
	"github.com/sigvard-ai/sigvard-go/internal/useragent"
)

// Requests answers the endpoint's latest calls from its request journal, newest first. query may be nil.
func (s *InferenceService) Requests(ctx context.Context, endpointID string, query *InferenceRequestsQuery, opts ...RequestOption) ([]DeployRequestView, error) {
	params := ListDeployRequestsParams{DeployID: endpointID}
	if query != nil && query.Take > 0 {
		params.Take = Ptr(query.Take)
	}
	return s.client.Raw.ListDeployRequests(ctx, params, opts...)
}

// Telemetry answers the endpoint's traffic by hour, today's requests and tokens, and its active keys.
func (s *InferenceService) Telemetry(ctx context.Context, endpointID string, opts ...RequestOption) (*DeployTelemetryView, error) {
	return s.client.Raw.GetDeployTelemetry(ctx, GetDeployTelemetryParams{DeployID: endpointID}, opts...)
}

// Samples answers the machine's recent samples while the endpoint runs: the card's memory, load, temperature and power.
func (s *InferenceService) Samples(ctx context.Context, endpointID string, opts ...RequestOption) ([]DeploySampleView, error) {
	return s.client.Raw.GetDeploySamples(ctx, GetDeploySamplesParams{DeployID: endpointID}, opts...)
}

// Client answers a small OpenAI-compatible client of one endpoint (package inference), called with that endpoint's
// key (from Keys.Create), never with the personal key this client holds; a personal access key is refused. Its calls
// answer this package's error classes (*RateLimitError, *NotFoundError, ...), each carrying the *inference.Error as
// its cause. opts are the inference client's own (WithBaseURL, WithHTTPClient, WithTimeout, ...); it does not share
// this client's HTTP client or base URL. Its OpenAIOptions give another OpenAI client what it needs instead.
func (s *InferenceService) Client(endpointKey string, opts ...inference.Option) (*inference.Client, error) {
	all := []inference.Option{
		inference.WithErrorMapper(inferenceError),
		inference.WithHeader("X-Sigvard-Client", "sigvard-go/"+Version),
		inference.WithHeader("User-Agent", useragent.Build(Version)),
	}
	if s.client.config.logger != nil {
		all = append(all, inference.WithLogger(s.client.config.logger))
	}
	return inference.NewClient(endpointKey, append(all, opts...)...)
}
