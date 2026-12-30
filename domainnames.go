package sendora

import (
	"fmt"
	"log/slog"
)

// DomainNames is a list of domains, such as those that a server is locked
// to. [NewDomainNames] makes one, and the zero value is an empty one. Two are
// equal under == when they hold the same names in the same order, as two
// slices cannot be, so a struct that holds one can be compared too.
type DomainNames struct {
	linkedList[string]
}

// NewDomainNames returns the list of names, in their order.
func NewDomainNames(names ...string) DomainNames {
	return DomainNames{linked(names)}
}

// Names returns the domains of the list, in their order, in a slice that the
// caller owns. It is nil for an empty list.
func (list DomainNames) Names() []string {
	return list.items()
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
