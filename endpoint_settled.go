package sigvard

// IsEndpointSettled is true for the statuses an endpoint rests in until someone acts: Running after a
// start, Stopped, Failed. The others (Created aside) pass on their own. It takes DeployView.Status or an
// EndpointStatus.
func IsEndpointSettled[S ~string](status S) bool {
	switch EndpointStatus(status) {
	case EndpointRunning, EndpointStopped, EndpointFailed:
		return true
	}
	return false
}
