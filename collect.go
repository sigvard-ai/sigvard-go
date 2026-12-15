package sigvard

import "iter"

// Collect gathers the items of a list, at most max of them (max <= 0: all), reading no page beyond the one that
// holds the last item it keeps; it answers what it gathered and the first error.
func Collect[T any](seq iter.Seq2[T, error], max int) ([]T, error) {
	items := []T{}
	if seq == nil {
		return items, nil
	}
	for item, err := range seq {
		if err != nil {
			return items, err
		}
		items = append(items, item)
		if max > 0 && len(items) >= max {
			break
		}
	}
	return items, nil
}
