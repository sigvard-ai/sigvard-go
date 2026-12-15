package sigvard

// EndpointStatus is an inference endpoint's status as the API answers it in DeployView.Status; open to
// statuses the platform adds later.
type EndpointStatus string

// The statuses of an endpoint.
const (
	// EndpointCreated: made, never started; nothing is rented.
	EndpointCreated EndpointStatus = "Created"
	// EndpointStarting: a machine is being rented and the model loaded.
	EndpointStarting EndpointStatus = "Starting"
	// EndpointRunning: serving calls, and costing, until it stops.
	EndpointRunning EndpointStatus = "Running"
	// EndpointStopping: draining its calls and giving its machine back.
	EndpointStopping EndpointStatus = "Stopping"
	// EndpointStopped: stopped, keeping its keys and settings for the next start.
	EndpointStopped EndpointStatus = "Stopped"
	// EndpointFailed: it could not start or stopped serving; DeployView.StopReason says why.
	EndpointFailed EndpointStatus = "Failed"
)
