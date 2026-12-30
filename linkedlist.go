package sendora

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"slices"
)

// Two are equal under == when they hold the same items in the same order, as
// two slices cannot be, so a struct that holds one can be compared too. The
// zero value is an empty one.
type linkedList[Item comparable] struct {
	// The first link, or nil in an empty list. Under ==, an interface
	// compares the value that it holds, through every link.
	first any
}

type link[Item comparable] struct {
	item Item
	// The link after this one, or nil after the last.
	next any
}

func linked[Item comparable](items []Item) linkedList[Item] {
	var list linkedList[Item]
	for _, item := range slices.Backward(items) {
		list.first = link[Item]{item: item, next: list.first}
	}

	return list
}

// A slice that the caller owns, nil for an empty list.
func (list linkedList[Item]) items() []Item {
	var items []Item
	for each, found := list.first.(link[Item]); found; each, found = each.next.(link[Item]) {
		items = append(items, each.item)
	}

	return items
}

// MarshalJSONTo writes the list as the API has it, an array of its items.
func (list linkedList[Item]) MarshalJSONTo(encoder *jsontext.Encoder) error {
	err := jsonv2.MarshalEncode(encoder, list.items())
	if err != nil {
		return fmt.Errorf("writing a list: %w", err)
	}

	return nil
}

// UnmarshalJSONFrom reads the array of items that the API answers.
func (list *linkedList[Item]) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	var items []Item

	err := jsonv2.UnmarshalDecode(decoder, &items)
	if err != nil {
		return err //nolint:wrapcheck // v2 gives its own error the place where it found the fault
	}

	*list = linked(items)

	return nil
}
