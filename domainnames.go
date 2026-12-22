package sendora

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"log/slog"
	"slices"
)

// DomainNames is a list of domains, such as those that a server is locked
// to. [NewDomainNames] makes one, and the zero value is an empty one. Two are
// equal under == when they hold the same names in the same order, as two
// slices cannot be, so a struct that holds one can be compared too.
type DomainNames struct {
	// The first domainName of a linked list, or nil in an empty one. Under
	// ==, an interface compares the value that it holds, through every link.
	first any
}

type domainName struct {
	name string
	// The domainName after this one, or nil after the last.
	next any
}

// NewDomainNames returns the list of names, in their order.
func NewDomainNames(names ...string) DomainNames {
	var list DomainNames
	for _, name := range slices.Backward(names) {
		list.first = domainName{name: name, next: list.first}
	}

	return list
}

// Names returns the domains of the list, in their order, in a slice that the
// caller owns. It is nil for an empty list.
func (list DomainNames) Names() []string {
	var names []string
	for link, found := list.first.(domainName); found; link, found = link.next.(domainName) {
		names = append(names, link.name)
	}

	return names
}

// MarshalJSONTo writes the list as the API takes it, an array of the names.
func (list DomainNames) MarshalJSONTo(encoder *jsontext.Encoder) error {
	err := jsonv2.MarshalEncode(encoder, list.Names())
	if err != nil {
		return fmt.Errorf("writing a list of domains: %w", err)
	}

	return nil
}

// UnmarshalJSONFrom reads the array of names that the API answers.
func (list *DomainNames) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	var names []string

	err := jsonv2.UnmarshalDecode(decoder, &names)
	if err != nil {
		return err //nolint:wrapcheck // v2 gives its own error the place where it found the fault
	}

	*list = NewDomainNames(names...)

	return nil
}

// Format prints the type alone, never the names, under every verb.
func (list DomainNames) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list DomainNames) LogValue() slog.Value {
	return list.shown().logValue()
}

func (DomainNames) shown() shown {
	return shown{typeName: "DomainNames"}
}
