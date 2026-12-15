package sigvard

// RunStatusFrame is a run's status as the run:{id}:status topic pushes it, with its failure when it failed.
type RunStatusFrame struct {
	// Status is the run's status as Runs.Get answers it: queued, acquiring, starting, running, paused, then completed,
	// failed or stopped (a cancel ends stopped). The machine's own setup is on run:{id}:provisioning, not here.
	Status RunStatus `json:"status"`
	// Failure says why the run failed, as the run page tells it; only on a failed run.
	Failure *RunFailureView `json:"failure,omitempty"`
}
