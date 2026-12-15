package sigvard

// Ptr answers a pointer to v, for the optional fields of a request: `Name: sigvard.Ptr("support-v3")`.
func Ptr[T any](v T) *T {
	return &v
}

// positive answers whether a number the platform may leave null is there and above zero.
func positive[T int | int64 | float64](v *T) bool {
	return v != nil && *v > 0
}
