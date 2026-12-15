package sigvard

import (
	"context"
	"iter"
)

// Pager reads a list page by page, whatever paging its route uses: offset with a total, cursor, until,
// before, page numbers. A namespace answers All as the list's iterator and offers Page for one page:
//
//	for row, err := range client.Datasets.Rows(id, nil).All(ctx) {
//		if err != nil {
//			return err
//		}
//		...
//	}
//
// The reading stops at the last page, at an empty page (even when it names a next one), and when the loop stops.
type Pager[T any, C any] struct {
	read  PageReader[T, C]
	first *C
}

// NewPager answers a pager that reads with read, from the cursor first (nil: the route's first page).
func NewPager[T any, C any](read PageReader[T, C], first *C) *Pager[T, C] {
	return &Pager[T, C]{read: read, first: first}
}

// Page reads one page, from cursor (nil: the first page).
func (p *Pager[T, C]) Page(ctx context.Context, cursor *C) (Page[T, C], error) {
	if cursor == nil {
		cursor = p.first
	}
	return p.read(ctx, cursor)
}

// Pages answers the pages in order, from the first; a failure ends them with the error.
func (p *Pager[T, C]) Pages(ctx context.Context) iter.Seq2[Page[T, C], error] {
	return func(yield func(Page[T, C], error) bool) {
		cursor := p.first
		for {
			page, err := p.read(ctx, cursor)
			if err != nil {
				yield(Page[T, C]{}, err)
				return
			}
			if !yield(page, nil) || page.Next == nil || len(page.Items) == 0 {
				return
			}
			cursor = page.Next
		}
	}
}

// All answers the items of every page in order; a failure ends them with the error.
func (p *Pager[T, C]) All(ctx context.Context) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for page, err := range p.Pages(ctx) {
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}
