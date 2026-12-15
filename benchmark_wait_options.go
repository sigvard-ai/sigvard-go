package sigvard

import "time"

// BenchmarkWaitOptions is how Inference.Benchmarks.WaitFor waits: until the benchmark is no longer
// pending. The deadline is the context's.
type BenchmarkWaitOptions struct {
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(benchmark *ServingBenchmarkView)
	// MaxPollInterval is the longest pause between reads: the wait reads on every push of the endpoint's live topic
	// and at least this often (only this often where the topic cannot be followed). Default 15 seconds.
	MaxPollInterval time.Duration
}
