package sigvard

// Page is one page of a list, and where the next one starts (nil on the last).
type Page[T any, C any] struct {
	Items []T
	Next  *C
}
