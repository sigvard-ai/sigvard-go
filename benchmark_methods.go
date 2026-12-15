package sigvard

import "context"

// Latest answers the endpoint's latest serving benchmark: a replay of requests on the running endpoint that measures
// its answer times. Its State is pending, then completed, stopped or unavailable.
func (s *BenchmarksService) Latest(ctx context.Context, endpointID string, opts ...RequestOption) (*ServingBenchmarkView, error) {
	return s.client.Raw.GetLatestServingBenchmark(ctx, GetLatestServingBenchmarkParams{DeployID: endpointID}, opts...)
}

// Get answers one benchmark.
func (s *BenchmarksService) Get(ctx context.Context, endpointID, benchmarkID string, opts ...RequestOption) (*ServingBenchmarkView, error) {
	return s.client.Raw.GetServingBenchmark(ctx, GetServingBenchmarkParams{DeployID: endpointID, BenchmarkID: benchmarkID}, opts...)
}

// Start starts a benchmark on the running endpoint under the id given (a new one when params is nil or its
// BenchmarkID empty) and answers that id. The endpoint must be running; it serves the replay on the machine it already
// holds.
func (s *BenchmarksService) Start(ctx context.Context, endpointID string, params *StartBenchmarkParams, opts ...RequestOption) (string, error) {
	benchmarkID := ""
	if params != nil {
		benchmarkID = params.BenchmarkID
	}
	if benchmarkID == "" {
		benchmarkID = newIdempotencyKey()
	}
	if err := s.client.Raw.StartServingBenchmark(ctx, StartServingBenchmarkParams{DeployID: endpointID, BenchmarkID: benchmarkID}, opts...); err != nil {
		return "", err
	}
	return benchmarkID, nil
}

// Stop stops a benchmark; what it measured so far is kept.
func (s *BenchmarksService) Stop(ctx context.Context, endpointID, benchmarkID string, opts ...RequestOption) error {
	return s.client.Raw.StopServingBenchmark(ctx, StopServingBenchmarkParams{DeployID: endpointID, BenchmarkID: benchmarkID}, opts...)
}

// WaitFor waits until the benchmark is no longer pending and answers it (completed or stopped); it answers an
// *UnexpectedStatusError carrying the benchmark when it ends unavailable, a *TimeoutError at the context's deadline.
// It follows the endpoint's benchmark topic, or polls where it cannot be followed.
func (s *BenchmarksService) WaitFor(ctx context.Context, endpointID, benchmarkID string, options *BenchmarkWaitOptions) (*ServingBenchmarkView, error) {
	var wait BenchmarkWaitOptions
	if options != nil {
		wait = *options
	}
	return WaitFor(ctx, WaitSpec[*ServingBenchmarkView]{
		Read: func(ctx context.Context) (*ServingBenchmarkView, error) {
			return s.Get(ctx, endpointID, benchmarkID)
		},
		Done: func(benchmark *ServingBenchmarkView) bool {
			return benchmark != nil && (benchmark.State == "completed" || benchmark.State == "stopped")
		},
		Ended: func(benchmark *ServingBenchmarkView) bool {
			return benchmark != nil && benchmark.State == "unavailable"
		},
		Status: func(benchmark *ServingBenchmarkView) string {
			if benchmark == nil {
				return ""
			}
			return benchmark.State
		},
		Describe:        "benchmark " + benchmarkID,
		OnUpdate:        wait.OnUpdate,
		Subscribe:       s.client.topicChanges(TopicDeployBenchmark.Pattern, endpointID),
		MaxPollInterval: wait.MaxPollInterval,
	})
}
