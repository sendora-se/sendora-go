package sendora

import (
	"fmt"
	"log/slog"
)

// SuppressedRecipients is a list of the recipients that an accepted message
// leaves out. [NewSuppressedRecipients] makes one, and the zero value is an
// empty one. Two are equal under == when they hold the same recipients in
// the same order, as two slices cannot be, so a struct that holds one can be
// compared too.
type SuppressedRecipients struct {
	linkedList[SuppressedRecipient]
}

// NewSuppressedRecipients returns the list of recipients, in their order.
func NewSuppressedRecipients(recipients ...SuppressedRecipient) SuppressedRecipients {
	return SuppressedRecipients{linked(recipients)}
}

// Recipients returns the recipients of the list, in their order, in a slice
// that the caller owns. It is nil for an empty list.
func (list SuppressedRecipients) Recipients() []SuppressedRecipient {
	return list.items()
}

// Format prints the type alone, never the recipients, under every verb.
func (list SuppressedRecipients) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list SuppressedRecipients) LogValue() slog.Value {
	return list.shown().logValue()
}

func (SuppressedRecipients) shown() shown {
	return shown{typeName: "SuppressedRecipients"}
}
