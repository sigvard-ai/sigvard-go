package sigvard

// RunConsoleLine is one line of a run's console, as Runs.Events streams it.
type RunConsoleLine struct {
	// Timestamp is when the line was written, as an ISO time.
	Timestamp string
	// Level is the line's level (info, warning, error, ...).
	Level string
	// Message is the line as the run page's console shows it.
	Message string
}
