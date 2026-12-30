package sendora

import (
	"fmt"
	"log/slog"
	"time"
)

// BroadcastDetail is a broadcast, how far it has come and what tracking
// recorded of it, as [BroadcastsResource.Get] returns it.
type BroadcastDetail struct {
	// BroadcastID is the broadcast's id, which its messages name.
	BroadcastID string `json:"broadcastId"`
	// StreamID is the broadcast stream that the messages go on.
	StreamID string `json:"streamId"`
	// Status says how far the broadcast has come.
	Status BroadcastStatus `json:"status"`
	// From is the sender's address.
	From string `json:"from"`
	// Subject is the subject line as the broadcast gave it, before any
	// substitution.
	Subject string `json:"subject"`
	// Tag is the label that the broadcast was sent with, or nil for none.
	Tag *string `json:"tag"`
	// Metadata holds the pairs that the broadcast was sent with.
	Metadata map[string]string `json:"metadata"`
	// Total is how many messages the API stored, once the suppressed
	// addresses were dropped.
	Total int64 `json:"total"`
	// Released is how many messages Sendora has handed to its mail server so
	// far. Once the broadcast is cancelled, it is how many had left it.
	Released int64 `json:"released"`
	// Failed is how many messages could not be handed over, or were
	// stopped by a cancel.
	Failed int64 `json:"failed"`
	// Suppressed is how many addresses the API dropped, since they stand on
	// the stream's suppression list.
	Suppressed int64 `json:"suppressed"`
	// SubmittedAt is when the API accepted the broadcast, in UTC.
	SubmittedAt time.Time `json:"submittedAt"`
	// CompletedAt is when every message was handed over or had failed, or the
	// broadcast was cancelled, in UTC, or nil before then.
	CompletedAt *time.Time `json:"completedAt"`
	// Opened counts the recipients with an open, machines' opens included,
	// or with a click that was likely a person's.
	Opened int64 `json:"opened"`
	// OpenedByPeople counts those of them who were likely people.
	OpenedByPeople int64 `json:"openedByPeople"`
	// Clicked counts the recipients who followed a link, machines' clicks
	// included.
	Clicked int64 `json:"clicked"`
	// ClickedByPeople counts those of them who were likely people.
	ClickedByPeople int64 `json:"clickedByPeople"`
	// Links holds each tracked link that a recipient followed, by its place
	// in the HTML.
	Links []BroadcastLink `json:"links"`
}

// BroadcastLink is a tracked link of a broadcast that a recipient followed.
type BroadcastLink struct {
	// Index is the link's place in the HTML, the same in every copy, from 0.
	Index int64 `json:"index"`
	// URL is where the first click led, or nil once it has gone with the
	// broadcast's content. A substitution can give the link another URL in
	// each copy.
	URL *string `json:"url"`
	// Clicked counts the recipients who followed the link, machines' clicks
	// included.
	Clicked int64 `json:"clicked"`
	// ClickedByPeople counts those of them who were likely people.
	ClickedByPeople int64 `json:"clickedByPeople"`
}

// Format prints the type, the broadcast's ids and the names of the other
// fields set, never their values, under every verb.
func (detail BroadcastDetail) Format(state fmt.State, verb rune) {
	detail.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (detail BroadcastDetail) LogValue() slog.Value {
	return detail.shown().logValue()
}

func (detail BroadcastDetail) shown() shown {
	return shown{
		typeName: "BroadcastDetail",
		named:    ids(valueOf("BroadcastID", detail.BroadcastID), valueOf("StreamID", detail.StreamID)),
		fields: []field{
			fieldOf("Status", detail.Status != ""),
			fieldOf("From", detail.From != ""),
			fieldOf("Subject", detail.Subject != ""),
			fieldOf("Tag", detail.Tag != nil),
			fieldOf("Metadata", detail.Metadata != nil),
			fieldOf("Total", detail.Total != 0),
			fieldOf("Released", detail.Released != 0),
			fieldOf("Failed", detail.Failed != 0),
			fieldOf("Suppressed", detail.Suppressed != 0),
			fieldOf("SubmittedAt", !detail.SubmittedAt.IsZero()),
			fieldOf("CompletedAt", detail.CompletedAt != nil),
			fieldOf("Opened", detail.Opened != 0),
			fieldOf("OpenedByPeople", detail.OpenedByPeople != 0),
			fieldOf("Clicked", detail.Clicked != 0),
			fieldOf("ClickedByPeople", detail.ClickedByPeople != 0),
			fieldOf("Links", detail.Links != nil),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (link BroadcastLink) Format(state fmt.State, verb rune) {
	link.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (link BroadcastLink) LogValue() slog.Value {
	return link.shown().logValue()
}

func (link BroadcastLink) shown() shown {
	return shown{typeName: "BroadcastLink", fields: []field{
		fieldOf("Index", link.Index != 0),
		fieldOf("URL", link.URL != nil),
		fieldOf("Clicked", link.Clicked != 0),
		fieldOf("ClickedByPeople", link.ClickedByPeople != 0),
	}}
}
