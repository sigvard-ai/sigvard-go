package sigvard

// Terminal, given in a wait's Until (Runs.WaitFor, Planner.Requirements.WaitFor, Runs.Exports.WaitForTracking), waits
// for any status the object ends in, whichever it is:
//
//	run, err := client.Runs.WaitFor(ctx, runID, &sigvard.RunWaitOptions{Until: []sigvard.RunStatus{sigvard.Terminal}})
//
// It is an untyped constant, so it fits the status type of every wait.
const Terminal = "terminal"
