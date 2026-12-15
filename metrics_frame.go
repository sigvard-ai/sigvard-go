package sigvard

// MetricsFrame is one training step of a run's metrics as the run:{id}:metrics topic pushes it: every series logged on
// that step.
type MetricsFrame struct {
	// Step is the training step.
	Step int64 `json:"step"`
	// Ts is the step's time by the machine's clock, in Unix seconds.
	Ts float64 `json:"ts"`
	// Values holds each series' value on the step by its name (train/loss, eval/loss, learning_rate, ...).
	Values map[string]float64 `json:"values"`
}
