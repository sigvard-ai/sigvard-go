package sigvard

import "strings"

// runRequireLimits refuses a call that spends money when one of its limits is missing, before anything is sent:
// names holds the fields' names in the reference and given whether each was given, in the same order.
func runRequireLimits(operationID string, names []string, given ...bool) error {
	var missing []string
	for i, name := range names {
		if i >= len(given) || !given[i] {
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return invalidFor(operationID, "Give "+strings.Join(missing, ", ")+": a call that spends money names it.")
}
