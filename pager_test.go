package sigvard

import (
	"context"
	"errors"
	"slices"
	"testing"
)

var pagedRows = []int{0, 1, 2, 3, 4, 5, 6}

func byOffsetPager(reads *[]int) *Pager[int, int] {
	first := 0
	return NewPager(func(_ context.Context, cursor *int) (Page[int, int], error) {
		offset := *cursor
		*reads = append(*reads, offset)
		end := min(offset+3, len(pagedRows))
		page := Page[int, int]{Items: pagedRows[offset:end]}
		if end < len(pagedRows) {
			page.Next = &end
		}
		return page, nil
	}, &first)
}

func TestPagerReadsEveryPageInOrder(t *testing.T) {
	var reads []int
	var seen []int
	for row, err := range byOffsetPager(&reads).All(context.Background()) {
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, row)
	}
	if !slices.Equal(seen, pagedRows) || !slices.Equal(reads, []int{0, 3, 6}) {
		t.Fatalf("seen %v, reads %v", seen, reads)
	}
}

func TestCollectStopsReadingOnceItHasWhatItAsks(t *testing.T) {
	var reads []int
	items, err := Collect(byOffsetPager(&reads).All(context.Background()), 4)
	if err != nil || !slices.Equal(items, []int{0, 1, 2, 3}) || !slices.Equal(reads, []int{0, 3}) {
		t.Fatalf("items %v, reads %v, err %v", items, reads, err)
	}
	all, err := Collect(byOffsetPager(&reads).All(context.Background()), 0)
	if err != nil || len(all) != 7 {
		t.Fatalf("all %v, err %v", all, err)
	}
}

func TestPagerStopsAtAnEmptyPageEvenWhenACursorCameWithIt(t *testing.T) {
	more := "more"
	reads := 0
	pager := NewPager(func(context.Context, *string) (Page[int, string], error) {
		reads++
		return Page[int, string]{Items: nil, Next: &more}, nil
	}, nil)
	items, err := Collect(pager.All(context.Background()), 0)
	if err != nil || len(items) != 0 || reads != 1 {
		t.Fatalf("items %v, reads %d, err %v", items, reads, err)
	}
}

func TestPagerEndsWithTheErrorOfAPage(t *testing.T) {
	failure := errors.New("boom")
	calls := 0
	pager := ByPageNumber(func(_ context.Context, page int) ([]int, bool, error) {
		calls++
		if page == 2 {
			return nil, false, failure
		}
		return []int{page}, true, nil
	})
	items, err := Collect(pager.All(context.Background()), 0)
	if !errors.Is(err, failure) || !slices.Equal(items, []int{1}) || calls != 2 {
		t.Fatalf("items %v, err %v, calls %d", items, err, calls)
	}
}

func TestPagingStylesFollowTheirCursors(t *testing.T) {
	ctx := context.Background()
	var offsets []int
	byOffset := ByOffset(func(_ context.Context, offset int) ([]int, int, int, error) {
		offsets = append(offsets, offset)
		end := min(offset+3, len(pagedRows))
		return pagedRows[offset:end], offset, len(pagedRows), nil
	})
	rows, _ := Collect(byOffset.All(ctx), 0)
	if !slices.Equal(rows, pagedRows) || !slices.Equal(offsets, []int{0, 3, 6}) {
		t.Fatalf("by offset: %v %v", rows, offsets)
	}

	var cursors []string
	byCursor := ByCursor(func(_ context.Context, cursor string) ([]string, string, error) {
		cursors = append(cursors, cursor)
		switch cursor {
		case "":
			return []string{"a", "b"}, "c1", nil
		default:
			return []string{"c"}, "", nil
		}
	})
	letters, _ := Collect(byCursor.All(ctx), 0)
	if !slices.Equal(letters, []string{"a", "b", "c"}) || !slices.Equal(cursors, []string{"", "c1"}) {
		t.Fatalf("by cursor: %v %v", letters, cursors)
	}
	page, err := byCursor.Page(ctx, nil)
	if err != nil || *page.Next != "c1" {
		t.Fatalf("one page: %+v %v", page, err)
	}

	var numbers []int
	byNumber := ByPageNumber(func(_ context.Context, page int) ([]int, bool, error) {
		numbers = append(numbers, page)
		return []int{page * 10}, page < 3, nil
	})
	tens, _ := Collect(byNumber.All(ctx), 0)
	if !slices.Equal(tens, []int{10, 20, 30}) || !slices.Equal(numbers, []int{1, 2, 3}) {
		t.Fatalf("by number: %v %v", tens, numbers)
	}

	whole, _ := Collect(WholeList(ctx, func(context.Context) ([]int, error) { return []int{1, 2}, nil }), 1)
	if !slices.Equal(whole, []int{1}) {
		t.Fatalf("whole list: %v", whole)
	}
}
