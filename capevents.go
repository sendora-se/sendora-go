package sendora

import (
	"fmt"
	"log/slog"
	"slices"
	"time"
)

// CapWarningEvent is the cap_warning event: 80 percent of a monthly cap on
// sending is used.
type CapWarningEvent struct {
	EventInfo

	// ServerID is the server whose own cap it is, or nil for the account's
	// cap or the one that its test servers share.
	ServerID *string `json:"serverId"`
	// Scope says whose cap it is.
	Scope LimitScope `json:"scope"`
	// Cap is how many emails the scope may send in the month.
	Cap int64 `json:"cap"`
	// Used is how many emails it has sent in the month so far.
	Used int64 `json:"used"`
	// PeriodStart is when the month that the counts are for began, in UTC. A
	// paying account's live servers count their months from the day and time
	// of its first payment, and every other server counts calendar months in
	// UTC.
	PeriodStart time.Time `json:"periodStart"`
	// PeriodEnd is when that month ends and the count starts again, in UTC.
	PeriodEnd time.Time `json:"periodEnd"`
	// OccurredAt is when the cap's use crossed 80 percent, in UTC.
	OccurredAt time.Time `json:"occurredAt"`
}

// CapReachedEvent is the cap_reached event: a send was refused, since a
// monthly cap on sending is used up.
type CapReachedEvent struct {
	EventInfo

	// ServerID is the server whose own cap it is, or nil for the account's
	// cap or the one that its test servers share.
	ServerID *string `json:"serverId"`
	// Scope says whose cap it is.
	Scope LimitScope `json:"scope"`
	// Cap is how many emails the scope may send in the month.
	Cap int64 `json:"cap"`
	// Used is how many emails it has sent in the month so far.
	Used int64 `json:"used"`
	// PeriodStart is when the month that the counts are for began, in UTC. A
	// paying account's live servers count their months from the day and time
	// of its first payment, and every other server counts calendar months in
	// UTC.
	PeriodStart time.Time `json:"periodStart"`
	// PeriodEnd is when that month ends and the count starts again, in UTC.
	PeriodEnd time.Time `json:"periodEnd"`
	// OccurredAt is when the send was refused, in UTC.
	OccurredAt time.Time `json:"occurredAt"`
}

// InboundCapWarningEvent is the inbound_cap_warning event: 80 percent of the
// account's monthly cap on received mail is used.
type InboundCapWarningEvent struct {
	EventInfo

	// Cap is how many emails the account may receive in the month.
	Cap int64 `json:"cap"`
	// Used is how many emails it has received in the month so far.
	Used int64 `json:"used"`
	// PeriodStart is when the month that the counts are for began, in UTC. A
	// paying account counts its months from the day and time of its first
	// payment, and any other account counts calendar months in UTC.
	PeriodStart time.Time `json:"periodStart"`
	// PeriodEnd is when that month ends and received mail counts from 0
	// again, in UTC.
	PeriodEnd time.Time `json:"periodEnd"`
	// OccurredAt is when the cap's use crossed 80 percent, in UTC.
	OccurredAt time.Time `json:"occurredAt"`
}

// InboundCapReachedEvent is the inbound_cap_reached event: the account's
// monthly cap on received mail is used up. Mail to the account is refused,
// and its senders try again later, until the month ends or the cap is
// raised.
type InboundCapReachedEvent struct {
	EventInfo

	// Cap is how many emails the account may receive in the month.
	Cap int64 `json:"cap"`
	// Used is how many emails it has received in the month so far.
	Used int64 `json:"used"`
	// PeriodStart is when the month that the counts are for began, in UTC. A
	// paying account counts its months from the day and time of its first
	// payment, and any other account counts calendar months in UTC.
	PeriodStart time.Time `json:"periodStart"`
	// PeriodEnd is when that month ends and received mail counts from 0
	// again, in UTC.
	PeriodEnd time.Time `json:"periodEnd"`
	// OccurredAt is when the cap was reached, in UTC.
	OccurredAt time.Time `json:"occurredAt"`
}

// Format prints the type, the ids of the delivery and the server, and the
// names of the other fields set, never their values, under every verb.
func (event CapWarningEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event CapWarningEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*CapWarningEvent) event() {}

func (event CapWarningEvent) shown() shown {
	return capShown("CapWarningEvent", event.EventInfo, event.ServerID, fieldOf("Scope", event.Scope != ""),
		fieldOf("Cap", event.Cap != 0), fieldOf("Used", event.Used != 0),
		fieldOf("PeriodStart", !event.PeriodStart.IsZero()), fieldOf("PeriodEnd", !event.PeriodEnd.IsZero()),
		fieldOf("OccurredAt", !event.OccurredAt.IsZero()))
}

// Format prints the type, the ids of the delivery and the server, and the
// names of the other fields set, never their values, under every verb.
func (event CapReachedEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event CapReachedEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*CapReachedEvent) event() {}

func (event CapReachedEvent) shown() shown {
	return capShown("CapReachedEvent", event.EventInfo, event.ServerID, fieldOf("Scope", event.Scope != ""),
		fieldOf("Cap", event.Cap != 0), fieldOf("Used", event.Used != 0),
		fieldOf("PeriodStart", !event.PeriodStart.IsZero()), fieldOf("PeriodEnd", !event.PeriodEnd.IsZero()),
		fieldOf("OccurredAt", !event.OccurredAt.IsZero()))
}

// Format prints the type, the delivery's id and the names of the other
// fields set, never their values, under every verb.
func (event InboundCapWarningEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event InboundCapWarningEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*InboundCapWarningEvent) event() {}

func (event InboundCapWarningEvent) shown() shown {
	return capShown("InboundCapWarningEvent", event.EventInfo, nil, fieldOf("Cap", event.Cap != 0),
		fieldOf("Used", event.Used != 0), fieldOf("PeriodStart", !event.PeriodStart.IsZero()),
		fieldOf("PeriodEnd", !event.PeriodEnd.IsZero()), fieldOf("OccurredAt", !event.OccurredAt.IsZero()))
}

// Format prints the type, the delivery's id and the names of the other
// fields set, never their values, under every verb.
func (event InboundCapReachedEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event InboundCapReachedEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*InboundCapReachedEvent) event() {}

func (event InboundCapReachedEvent) shown() shown {
	return capShown("InboundCapReachedEvent", event.EventInfo, nil, fieldOf("Cap", event.Cap != 0),
		fieldOf("Used", event.Used != 0), fieldOf("PeriodStart", !event.PeriodStart.IsZero()),
		fieldOf("PeriodEnd", !event.PeriodEnd.IsZero()), fieldOf("OccurredAt", !event.OccurredAt.IsZero()))
}

func capShown(typeName string, info EventInfo, serverID *string, own ...field) shown {
	return shown{
		typeName: typeName,
		named:    slices.Concat(info.shownIDs(), ids(valueOf("ServerID", held(serverID)))),
		fields:   slices.Concat(info.shownFields(), own),
	}
}
