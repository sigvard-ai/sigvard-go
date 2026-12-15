package sigvard

// LaunchedRun is what a launch or a relaunch answers: the run, and the key that names this launch.
type LaunchedRun struct {
	// ID is the run's id (a launched draft keeps its id as the run's).
	ID string
	// IdempotencyKey is the Idempotency-Key the launch was sent with. Sent again with the same body within 24 hours, the
	// launch is answered as the first one was, with nothing rented or charged twice: pass it with WithIdempotencyKey to
	// try again safely.
	IdempotencyKey string
}
