package sigvard

import "time"

// EndpointWaitOptions is what Inference.Endpoints.WaitFor waits for; the deadline is the context's. With
// none of Until, UntilTerminal and UntilFunc set it waits for Running.
type EndpointWaitOptions struct {
	// Until is the status, or any of the statuses, waited for.
	Until []EndpointStatus
	// UntilTerminal waits for any settled status: Running, Stopped or Failed (IsEndpointSettled).
	UntilTerminal bool
	// UntilFunc waits until it is true of the endpoint; it wins over Until and UntilTerminal.
	UntilFunc func(endpoint *DeployView) bool
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(endpoint *DeployView)
	// MaxPollInterval is the longest pause between reads: the wait reads on every push of the endpoint's live topic
	// and at least this often (only this often where the topic cannot be followed). Default 15 seconds.
	MaxPollInterval time.Duration
}
