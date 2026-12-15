package sigvard

import "encoding/json"

// invocationResult is a hub's completion of an invocation: its result, or the error it answered.
type invocationResult struct {
	result json.RawMessage
	err    error
}
