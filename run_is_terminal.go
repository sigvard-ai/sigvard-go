package sigvard

import "slices"

// runTerminalStatuses are the statuses a run ends in (RunStatusExtensions.IsTerminal): nothing moves it on from them but
// a relaunch.
var runTerminalStatuses = []string{string(RunStatusCompleted), string(RunStatusFailed), string(RunStatusCancelled),
	string(RunStatusStopped)}

// IsRunTerminal is true for the statuses a run ends in: completed, failed, cancelled and stopped. A paused run has not
// ended: it holds its machine, and costs, until it is resumed or cancelled.
func IsRunTerminal(status RunStatus) bool {
	return slices.Contains(runTerminalStatuses, string(status))
}
