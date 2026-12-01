package sendora

import (
	"fmt"
	"iter"
	"net/url"
	"strconv"
	"unicode/utf8"
)

// The first page comes after start, which is empty for the list's first,
// and each one after it after the next of the page before. A page is
// fetched only when the loop reaches it, and none after a break. A page
// that fails yields its error once, with no item, and ends the loop.
func pages[Page, Item any](start string, fetch func(after string) (*Page, error),
	read func(*Page) ([]Item, *string),
) iter.Seq2[*Item, error] {
	return func(yield func(*Item, error) bool) {
		after := start

		for {
			page, err := fetch(after)
			if err != nil {
				yield(nil, err)

				return
			}

			items, next := read(page)
			for index := range items {
				if !yield(&items[index], nil) {
					return
				}
			}

			// A request leaves an empty after out, so an empty next would
			// start the list again.
			if next == nil || *next == "" {
				return
			}

			after = *next
		}
	}
}

// A page's place in a list as a query of the API's takes it, each field at
// its zero value left out. An after that is not UTF-8 fails with an error
// that wraps ErrInvalidArgument and names the field, never its value.
func pageQuery(limit int64, after string) (url.Values, error) {
	if !utf8.ValidString(after) {
		return nil, fmt.Errorf("%w: the query's After is not valid UTF-8", ErrInvalidArgument)
	}

	values := url.Values{}
	if limit != 0 {
		values.Set("limit", strconv.FormatInt(limit, 10))
	}

	if after != "" {
		values.Set("after", after)
	}

	return values, nil
}
