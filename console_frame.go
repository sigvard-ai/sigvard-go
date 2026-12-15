package sigvard

// ConsoleFrame is one console line of a run as the run:{id}:events topic pushes it.
type ConsoleFrame struct {
	// Ts is when the line was written, in Unix seconds.
	Ts float64 `json:"ts"`
	// Level is the line's level (info, warning, error, ...).
	Level string `json:"level"`
	// Message is the line as the run page's console shows it.
	Message string `json:"message"`
}
