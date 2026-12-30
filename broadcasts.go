package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// BroadcastsResource sends, follows and cancels broadcasts: one message to
// many, on a broadcast stream of the key's server. Every broadcast goes
// under an idempotency key, the caller's or a new one, so that a retry
// never sends it twice.
type BroadcastsResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// SendBroadcastRequest is a broadcast to send, as [BroadcastsResource.Send]
// takes it: the content once, and an entry of Messages for each message. A
// field left at its zero value is not sent.
//
// The API needs Text, HTML or both, and each must hold {{ unsubscribe_url }}
// where the recipient's own unsubscribe link goes. The SDK checks no value
// that the API checks, since the API names each field that is wrong.
type SendBroadcastRequest struct {
	// StreamID is the broadcast stream of the server that the messages go
	// on.
	StreamID string `json:"streamId"`
	// From is the sender, whose domain must be a verified sending domain of
	// the account, and one that the server may send from. A test server may
	// also send from any address at simulator.sendora.se.
	From Address `json:"from"`
	// Subject is the subject line, from 1 to 998 characters.
	Subject string `json:"subject"`
	// Text is the plain-text part.
	Text string `json:"text,omitzero"`
	// HTML is the HTML part.
	HTML string `json:"html,omitzero"`
	// Headers holds custom headers on every message, by name. The API
	// refuses a header that Sendora sets itself, the List-Unsubscribe pair
	// included.
	Headers map[string]string `json:"headers,omitzero"`
	// Attachments holds the files that go with every message. At most 20
	// fit, and the broadcast may not pass 50 MB once built.
	Attachments []Attachment `json:"attachments,omitzero"`
	// Tag is a label of up to 100 characters, on the broadcast and on each
	// of its messages.
	Tag string `json:"tag,omitzero"`
	// Metadata holds up to 20 pairs of the program's own, on the broadcast
	// and on each of its messages.
	Metadata map[string]string `json:"metadata,omitzero"`
	// TrackOpens sets whether the opens of every message are tracked,
	// whatever the stream's setting says, and nil lets the stream decide.
	// True fails with [ErrorCodeTrackingNotConfirmed] until an administrator
	// has switched tracking on in the dashboard.
	TrackOpens *bool `json:"trackOpens,omitzero"`
	// TrackLinks sets whether the links of every message are tracked, as
	// TrackOpens sets their opens.
	TrackLinks *bool `json:"trackLinks,omitzero"`
	// Messages holds an entry for each message, from 1 to 50,000. A longer
	// list goes as several broadcasts under one Tag.
	Messages []BroadcastMessageEntry `json:"messages"`
}

// BroadcastMessageEntry is one message of a broadcast: its recipients, and
// what is its own beside the content that every message of the broadcast
// shares.
type BroadcastMessageEntry struct {
	// To holds the message's recipients. At most 50 fit across To, Cc and
	// Bcc.
	To []Address `json:"to"`
	// Cc holds the recipients whom every recipient of the message sees.
	Cc []Address `json:"cc,omitzero"`
	// Bcc holds the recipients hidden from the others.
	Bcc []Address `json:"bcc,omitzero"`
	// Metadata holds up to 20 pairs for this message, which win over the
	// broadcast's pairs of the same names.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Headers holds custom headers for this message, which win over the
	// broadcast's headers of the same names.
	Headers map[string]string `json:"headers,omitzero"`
	// Substitutions holds up to 20 values, each of which takes the place of
	// {{ key }} in this message's subject, text and HTML. A key that the
	// content names and the message does not give fails the broadcast with
	// [ErrorCodeSubstitutionMissing].
	Substitutions map[string]string `json:"substitutions,omitzero"`
}

// BroadcastQuery says which page of the server's broadcasts
// [BroadcastsResource.List] returns: how many it holds, and where it starts.
// A query with nothing set is the first page, of 50 broadcasts.
type BroadcastQuery struct {
	// Limit sets how many broadcasts a page holds, from 1 to 100, and 50
	// when it is 0.
	Limit int64
	// After starts after a page, from the page's Next.
	After string
}

// AcceptedBroadcast is what [BroadcastsResource.Send] returns once the API
// has stored the broadcast. Sendora sends its messages from then on, and
// [BroadcastsResource.Get] follows how far they have come.
type AcceptedBroadcast struct {
	// BroadcastID is the broadcast's id, which its messages name, and which
	// Get and Cancel take.
	BroadcastID string `json:"broadcastId"`
	// Status is where the broadcast stands.
	Status AcceptedBroadcastStatus `json:"status"`
	// Total is how many messages the API stored, each a message in the log.
	Total int64 `json:"total"`
	// Suppressed is how many addresses the API dropped, since they stand on
	// the stream's suppression list.
	Suppressed int64 `json:"suppressed"`
	// SubmittedAt is when the API accepted the broadcast, in UTC.
	SubmittedAt time.Time `json:"submittedAt"`
	// Test reports whether the broadcast went to a test server, whose
	// messages go through everything but delivery.
	Test bool `json:"test"`
}

// BroadcastPage is one page of the server's broadcasts.
type BroadcastPage struct {
	// Broadcasts holds the page's broadcasts, newest first.
	Broadcasts []Broadcast `json:"broadcasts"`
	// Next is what the next page's query takes as After, or nil on the last
	// page.
	Next *string `json:"next"`
}

// Broadcast is a broadcast and how far it has come, as a page of
// [BroadcastsResource.List] and [BroadcastsResource.Cancel] return it.
// [BroadcastDetail] holds what tracking recorded of it too.
type Broadcast struct {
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
}

// Send sends a broadcast, and returns once the API has stored it: the
// content once, and a message for each entry, each a message in the log
// with events and webhooks of its own. Each goes out with its recipient's
// own unsubscribe link where {{ unsubscribe_url }} stands. An address on
// the stream's suppression list is dropped and counted in Suppressed, and a
// broadcast whose every address is suppressed fails with
// [ErrorCodeRecipientSuppressed].
//
// Send goes under a new idempotency key, or under the caller's from
// [WithIdempotencyKey], which the error of a failed send returns, so that
// repeating the send under it sends nothing twice. The API keeps a key for
// 24 hours, and refuses another broadcast under it.
//
// Send fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of the broadcast is not UTF-8.
func (resource BroadcastsResource) Send(ctx context.Context, broadcast SendBroadcastRequest, options ...CallOption,
) (*AcceptedBroadcast, error) {
	body, err := bodyOf(broadcast)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Broadcasts.Send", method: http.MethodPost, route: "/v1/broadcasts",
		body: body, keyed: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[AcceptedBroadcast](ctx, resource.calls(), request)
}

// List returns one page of the server's broadcasts, newest first. Pass the
// page's Next as the next query's After.
//
// List fails with an error that wraps [ErrInvalidArgument], before any
// request, when the query's After is not UTF-8.
func (resource BroadcastsResource) List(ctx context.Context, query BroadcastQuery, options ...CallOption,
) (*BroadcastPage, error) {
	values, err := pageQuery(query.Limit, query.After)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Broadcasts.List", method: http.MethodGet, route: "/v1/broadcasts",
		query: values, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[BroadcastPage](ctx, resource.calls(), request)
}

// Get returns a broadcast, how far it has come and what tracking recorded of
// it. Released and Failed grow as Sendora hands its messages to the mail
// server, and Status is [BroadcastStatusCompleted] once every message is
// handed over or has failed.
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when broadcastID is empty, . or .., or not UTF-8.
func (resource BroadcastsResource) Get(ctx context.Context, broadcastID string, options ...CallOption,
) (*BroadcastDetail, error) {
	escaped, err := segment("broadcastID", broadcastID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Broadcasts.Get", method: http.MethodGet, route: "/v1/broadcasts/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[BroadcastDetail](ctx, resource.calls(), request)
}

// Cancel stops every message of a broadcast that has not left Sendora, also
// those that wait at its mail server, and returns the broadcast. The
// messages that it stops count as failed, and Released then counts those
// that had left. A completed broadcast can be cancelled while any of its
// messages waits. With no message left to stop, Cancel fails with
// [ErrorCodeBroadcastNotOpen], as does a cancel repeated after its answer
// was lost, since the first took effect.
//
// Cancel fails with an error that wraps [ErrInvalidArgument], before any
// request, when broadcastID is empty, . or .., or not UTF-8.
func (resource BroadcastsResource) Cancel(ctx context.Context, broadcastID string, options ...CallOption,
) (*Broadcast, error) {
	escaped, err := segment("broadcastID", broadcastID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Broadcasts.Cancel", method: http.MethodPost,
		route: "/v1/broadcasts/{id}/cancel", ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Broadcast](ctx, resource.calls(), request)
}

// Format prints the type alone under every verb.
func (resource BroadcastsResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource BroadcastsResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (BroadcastsResource) shown() shown {
	return shown{typeName: "BroadcastsResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (broadcast SendBroadcastRequest) Format(state fmt.State, verb rune) {
	broadcast.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (broadcast SendBroadcastRequest) LogValue() slog.Value {
	return broadcast.shown().logValue()
}

func (broadcast SendBroadcastRequest) shown() shown {
	return shown{typeName: "SendBroadcastRequest", fields: []field{
		fieldOf("StreamID", broadcast.StreamID != ""),
		fieldOf("From", broadcast.From != Address{}),
		fieldOf("Subject", broadcast.Subject != ""),
		fieldOf("Text", broadcast.Text != ""),
		fieldOf("HTML", broadcast.HTML != ""),
		fieldOf("Headers", broadcast.Headers != nil),
		fieldOf("Attachments", broadcast.Attachments != nil),
		fieldOf("Tag", broadcast.Tag != ""),
		fieldOf("Metadata", broadcast.Metadata != nil),
		fieldOf("TrackOpens", broadcast.TrackOpens != nil),
		fieldOf("TrackLinks", broadcast.TrackLinks != nil),
		fieldOf("Messages", broadcast.Messages != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (entry BroadcastMessageEntry) Format(state fmt.State, verb rune) {
	entry.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (entry BroadcastMessageEntry) LogValue() slog.Value {
	return entry.shown().logValue()
}

func (entry BroadcastMessageEntry) shown() shown {
	return shown{typeName: "BroadcastMessageEntry", fields: []field{
		fieldOf("To", entry.To != nil),
		fieldOf("Cc", entry.Cc != nil),
		fieldOf("Bcc", entry.Bcc != nil),
		fieldOf("Metadata", entry.Metadata != nil),
		fieldOf("Headers", entry.Headers != nil),
		fieldOf("Substitutions", entry.Substitutions != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (query BroadcastQuery) Format(state fmt.State, verb rune) {
	query.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (query BroadcastQuery) LogValue() slog.Value {
	return query.shown().logValue()
}

func (query BroadcastQuery) shown() shown {
	return shown{typeName: "BroadcastQuery", fields: []field{
		fieldOf("Limit", query.Limit != 0),
		fieldOf("After", query.After != ""),
	}}
}

// Format prints the type, the broadcast's id and the names of the other
// fields set, never their values, under every verb.
func (accepted AcceptedBroadcast) Format(state fmt.State, verb rune) {
	accepted.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (accepted AcceptedBroadcast) LogValue() slog.Value {
	return accepted.shown().logValue()
}

func (accepted AcceptedBroadcast) shown() shown {
	return shown{
		typeName: "AcceptedBroadcast",
		named:    ids(valueOf("BroadcastID", accepted.BroadcastID)),
		fields: []field{
			fieldOf("Status", accepted.Status != ""),
			fieldOf("Total", accepted.Total != 0),
			fieldOf("Suppressed", accepted.Suppressed != 0),
			fieldOf("SubmittedAt", !accepted.SubmittedAt.IsZero()),
			fieldOf("Test", accepted.Test),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (page BroadcastPage) Format(state fmt.State, verb rune) {
	page.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (page BroadcastPage) LogValue() slog.Value {
	return page.shown().logValue()
}

func (page BroadcastPage) shown() shown {
	return shown{typeName: "BroadcastPage", fields: []field{
		fieldOf("Broadcasts", page.Broadcasts != nil),
		fieldOf("Next", page.Next != nil),
	}}
}

// Format prints the type, the broadcast's ids and the names of the other
// fields set, never their values, under every verb.
func (broadcast Broadcast) Format(state fmt.State, verb rune) {
	broadcast.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (broadcast Broadcast) LogValue() slog.Value {
	return broadcast.shown().logValue()
}

func (broadcast Broadcast) shown() shown {
	return shown{
		typeName: "Broadcast",
		named:    ids(valueOf("BroadcastID", broadcast.BroadcastID), valueOf("StreamID", broadcast.StreamID)),
		fields: []field{
			fieldOf("Status", broadcast.Status != ""),
			fieldOf("From", broadcast.From != ""),
			fieldOf("Subject", broadcast.Subject != ""),
			fieldOf("Tag", broadcast.Tag != nil),
			fieldOf("Metadata", broadcast.Metadata != nil),
			fieldOf("Total", broadcast.Total != 0),
			fieldOf("Released", broadcast.Released != 0),
			fieldOf("Failed", broadcast.Failed != 0),
			fieldOf("Suppressed", broadcast.Suppressed != 0),
			fieldOf("SubmittedAt", !broadcast.SubmittedAt.IsZero()),
			fieldOf("CompletedAt", broadcast.CompletedAt != nil),
		},
	}
}
