package sigvard

// RunMetricPoint is one value of one series of a run's metrics, as Runs.Metrics streams it.
type RunMetricPoint struct {
	// Name is the series (train/loss, eval/loss, learning_rate, ...).
	Name string
	// Step is the training step.
	Step int
	// Value is the value on that step.
	Value float64
	// WallTime is when the step was logged, as an ISO time.
	WallTime string
}
