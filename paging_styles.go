package sigvard

import (
	"context"
	"iter"
)

// The five paging styles of the API, each as a Pager or an iterator, so a namespace writes only the read of
// one page:
//   - a whole list (most lists): WholeList;
//   - Offset/Limit with a total (rows, catalogue pages): ByOffset, or NewPager with the route's own next offset;
//   - limit/cursor (the Hub search), limit/until (run events), limit/before (ledger, top-ups): ByCursor;
//   - page numbers with "has more" (saved comparisons): ByPageNumber.

// WholeList answers a list the API answers whole as an iterator, read once when the loop starts.
func WholeList[T any](ctx context.Context, read func(ctx context.Context) ([]T, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		items, err := read(ctx)
		if err != nil {
			var zero T
			yield(zero, err)
			return
		}
		for _, item := range items {
			if !yield(item, nil) {
				return
			}
		}
	}
}

// ByOffset pages a list by offset from 0: read answers the items from offset, the offset the API says they start at
// (the offset asked when it does not say) and the total; the next page starts where these items end, until the total.
func ByOffset[T any](read func(ctx context.Context, offset int) (items []T, at int, total int, err error)) *Pager[T, int] {
	first := 0
	return NewPager(func(ctx context.Context, cursor *int) (Page[T, int], error) {
		offset := 0
		if cursor != nil {
			offset = *cursor
		}
		items, at, total, err := read(ctx, offset)
		if err != nil {
			return Page[T, int]{}, err
		}
		page := Page[T, int]{Items: items}
		if reached := at + len(items); reached < total {
			page.Next = &reached
		}
		return page, nil
	}, &first)
}

// ByCursor pages a list by a text cursor: read answers the items after cursor ("" for the first page) and the cursor
// of the next page ("" on the last). It serves cursor, until and before alike.
func ByCursor[T any](read func(ctx context.Context, cursor string) (items []T, next string, err error)) *Pager[T, string] {
	return NewPager(func(ctx context.Context, cursor *string) (Page[T, string], error) {
		from := ""
		if cursor != nil {
			from = *cursor
		}
		items, next, err := read(ctx, from)
		if err != nil {
			return Page[T, string]{}, err
		}
		page := Page[T, string]{Items: items}
		if next != "" {
			page.Next = &next
		}
		return page, nil
	}, nil)
}

// ByPageNumber pages a list by page number from 1: read answers the page's items and whether more pages follow.
func ByPageNumber[T any](read func(ctx context.Context, page int) (items []T, more bool, err error)) *Pager[T, int] {
	first := 1
	return NewPager(func(ctx context.Context, cursor *int) (Page[T, int], error) {
		number := 1
		if cursor != nil {
			number = *cursor
		}
		items, more, err := read(ctx, number)
		if err != nil {
			return Page[T, int]{}, err
		}
		page := Page[T, int]{Items: items}
		if more {
			next := number + 1
			page.Next = &next
		}
		return page, nil
	}, &first)
}
