package sigvard

import "context"

// PageReader reads the page of a list that starts at cursor (nil: the first page).
type PageReader[T any, C any] func(ctx context.Context, cursor *C) (Page[T, C], error)
