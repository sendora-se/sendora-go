package sendora

import (
	"fmt"
	"log/slog"
)

// OldDKIMRecords is a list of the DNS records that a domain's earlier DKIM
// keys left. [NewOldDKIMRecords] makes one, and the zero value is an empty
// one. Two are equal under == when they hold the same records in the same
// order, as two slices cannot be, so a struct that holds one can be compared
// too.
type OldDKIMRecords struct {
	linkedList[OldDKIMRecord]
}

// NewOldDKIMRecords returns the list of records, in their order.
func NewOldDKIMRecords(records ...OldDKIMRecord) OldDKIMRecords {
	return OldDKIMRecords{linked(records)}
}

// Records returns the records of the list, in their order, in a slice that
// the caller owns. It is nil for an empty list.
func (list OldDKIMRecords) Records() []OldDKIMRecord {
	return list.items()
}

// Format prints the type alone, never the records, under every verb.
func (list OldDKIMRecords) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list OldDKIMRecords) LogValue() slog.Value {
	return list.shown().logValue()
}

func (OldDKIMRecords) shown() shown {
	return shown{typeName: "OldDKIMRecords"}
}
