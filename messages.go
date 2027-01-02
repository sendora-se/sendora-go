package sendora

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"slices"
	"time"
)

// MessagesResource reads the message log of the key's server: one message
// with its timeline, or a search. The log never returns a message's text or
// HTML.
type MessagesResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// MessageSearch is the filters of a search of the message log, as
// [MessagesResource.Search] takes them. Every filter is optional, and a
// search with none lists the whole log, newest first.
type MessageSearch struct {
	// Recipient finds messages to an address, in To, Cc or Bcc. A whole
	// address matches exactly. Anything else of three characters or more
	// matches anywhere in an address, such as kommun.se. Without a Status,
	// messages that left the address out match too.
	Recipient string `json:"recipient,omitzero"`
	// StreamID finds messages on a stream of the server.
	StreamID string `json:"streamId,omitzero"`
	// BroadcastID finds the messages of a broadcast.
	BroadcastID string `json:"broadcastId,omitzero"`
	// Tag finds messages sent with a label.
	Tag string `json:"tag,omitzero"`
	// Status finds messages with at least one recipient in a status, or in
	// any of up to five.
	Status []RecipientStatus `json:"status,omitzero"`
	// From finds messages that the API accepted at this time or later.
	From time.Time `json:"from,omitzero"`
	// To finds messages that the API accepted before this time.
	To time.Time `json:"to,omitzero"`
	// Limit sets how many messages a page holds, from 1 to 100, and 50 when
	// it is 0.
	Limit int64 `json:"limit,omitzero"`
	// After starts after a page, from the page's Next.
	After string `json:"after,omitzero"`
}

// MessagePage is one page of a search of the message log.
type MessagePage struct {
	// Messages holds the page's messages, newest first.
	Messages []Message `json:"messages"`
	// Next is what the next page's search takes as After, or nil on the last
	// page.
	Next *string `json:"next"`
}

// Message is one message of a search of the message log. [MessageDetail]
// holds its timeline too.
type Message struct {
	// MessageID is the message's id, which its events and the webhooks name.
	MessageID string `json:"messageId"`
	// StreamID is the stream that the message went on.
	StreamID string `json:"streamId"`
	// BroadcastID is the broadcast that the message belongs to, or nil for
	// none.
	BroadcastID *string `json:"broadcastId"`
	// Status says whether Sendora's mail server has the message. Each
	// recipient's own Status says what became of it.
	Status MessageStatus `json:"status"`
	// From is the sender's address.
	From string `json:"from"`
	// Subject is the subject line.
	Subject string `json:"subject"`
	// Tag is the label that the message was sent with, or nil for none.
	Tag *string `json:"tag"`
	// Metadata holds the pairs that the message was sent with.
	Metadata map[string]string `json:"metadata"`
	// SubmittedAt is when the API accepted the message, in UTC.
	SubmittedAt time.Time `json:"submittedAt"`
	// Test reports whether the message went through a test server, whose
	// events are simulated and which delivers nothing.
	Test bool `json:"test"`
	// Recipients holds each recipient that the message went to, and where
	// its copy stands.
	Recipients []MessageRecipient `json:"recipients"`
	// Suppressed holds each recipient that the message left out, since the
	// address was on the stream's suppression list. It is empty when the
	// message went to everybody, and on a message of a broadcast, which
	// counts them in all.
	Suppressed []SuppressedMessageRecipient `json:"suppressed"`
}

// SuppressedMessageRecipient is a recipient that a message left out, since
// the address was on the stream's suppression list.
type SuppressedMessageRecipient struct {
	// Address is the recipient's address, as the message wrote it.
	Address string `json:"address"`
	// Kind says which field of the message named the recipient.
	Kind RecipientKind `json:"kind"`
	// Reason says why the list held the address when the message was sent.
	Reason SuppressionReason `json:"reason"`
}

// MessageRecipient is one recipient of a message, and where its copy
// stands.
type MessageRecipient struct {
	// Address is the recipient's address.
	Address string `json:"address"`
	// Kind says which field of the message named the recipient.
	Kind RecipientKind `json:"kind"`
	// Status says what became of the message for this recipient.
	Status RecipientStatus `json:"status"`
	// Tracked reports whether tracking applied to this recipient's copy when
	// it left.
	Tracked bool `json:"tracked"`
	// Opens is how many opens tracking recorded, machines' included.
	Opens int64 `json:"opens"`
	// Clicks is how many clicks tracking recorded, machines' included.
	Clicks int64 `json:"clicks"`
	// FirstOpenAt is the time of the first open, or of the first click that
	// was likely a person's, in UTC, or nil for none.
	FirstOpenAt *time.Time `json:"firstOpenAt"`
	// FirstHumanOpenAt is the time of the first open or click that was
	// likely a person's, in UTC, or nil for none.
	FirstHumanOpenAt *time.Time `json:"firstHumanOpenAt"`
}

// Get returns one message as the log holds it, with its timeline.
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when messageID is empty, . or .., or not UTF-8.
func (resource MessagesResource) Get(ctx context.Context, messageID string, options ...CallOption,
) (*MessageDetail, error) {
	escaped, err := segment("messageID", messageID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Messages.Get", method: http.MethodGet, route: "/v1/messages/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[MessageDetail](ctx, resource.calls(), request)
}

// Search returns one page of the messages that the search matches, newest
// first. Pass the page's Next as the next search's After, or range over
// [MessagesResource.SearchAll] instead.
//
// Search fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of the search is not UTF-8.
func (resource MessagesResource) Search(ctx context.Context, search MessageSearch, options ...CallOption,
) (*MessagePage, error) {
	return searchPage(ctx, resource.calls(), "Messages.Search", search, options)
}

// SearchAll returns every message that the search matches, newest first,
// starting after the search's After. It fetches a page only when the loop
// reaches it, and none after a break. A page that fails yields its error
// once, with no message, and ends the loop, as does a search that fails
// before any request.
func (resource MessagesResource) SearchAll(ctx context.Context, search MessageSearch, options ...CallOption,
) iter.Seq2[*Message, error] {
	// Each page sends the statuses that the search held when it started.
	search.Status = slices.Clone(search.Status)
	calls := resource.calls()

	return pages(search.After, func(after string) (*MessagePage, error) {
		page := search
		page.After = after

		return searchPage(ctx, calls, "Messages.SearchAll", page, options)
	}, func(page *MessagePage) ([]Message, *string) {
		return page.Messages, page.Next
	})
}

// Format prints the type alone under every verb.
func (resource MessagesResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource MessagesResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (MessagesResource) shown() shown {
	return shown{typeName: "MessagesResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (search MessageSearch) Format(state fmt.State, verb rune) {
	search.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (search MessageSearch) LogValue() slog.Value {
	return search.shown().logValue()
}

func (search MessageSearch) shown() shown {
	return shown{typeName: "MessageSearch", fields: []field{
		fieldOf("Recipient", search.Recipient != ""),
		fieldOf("StreamID", search.StreamID != ""),
		fieldOf("BroadcastID", search.BroadcastID != ""),
		fieldOf("Tag", search.Tag != ""),
		fieldOf("Status", search.Status != nil),
		fieldOf("From", !search.From.IsZero()),
		fieldOf("To", !search.To.IsZero()),
		fieldOf("Limit", search.Limit != 0),
		fieldOf("After", search.After != ""),
	}}
}

func searchPage(ctx context.Context, calls caller, operation string, search MessageSearch, options []CallOption,
) (*MessagePage, error) {
	body, err := bodyOf(search.written())
	if err != nil {
		return nil, err
	}

	request, err := call{operation: operation, method: http.MethodPost, route: "/v1/messages/search", body: body,
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[MessagePage](ctx, calls, request)
}

// A search as the API takes it: one status as a string and several as a
// list, as the other SDKs send them.
type searchBody struct {
	MessageSearch

	Status any `json:"status,omitzero"`
}

func (search MessageSearch) written() searchBody {
	body := searchBody{MessageSearch: search}
	if len(search.Status) == 1 {
		body.Status = search.Status[0]
	} else if search.Status != nil {
		body.Status = search.Status
	}

	return body
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (page MessagePage) Format(state fmt.State, verb rune) {
	page.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (page MessagePage) LogValue() slog.Value {
	return page.shown().logValue()
}

func (page MessagePage) shown() shown {
	return shown{typeName: "MessagePage", fields: []field{
		fieldOf("Messages", page.Messages != nil),
		fieldOf("Next", page.Next != nil),
	}}
}

// Format prints the type, the message's ids and the names of the other
// fields set, never their values, under every verb.
func (message Message) Format(state fmt.State, verb rune) {
	message.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (message Message) LogValue() slog.Value {
	return message.shown().logValue()
}

func (message Message) shown() shown {
	return shown{
		typeName: "Message",
		named: ids(valueOf("MessageID", message.MessageID), valueOf("StreamID", message.StreamID),
			valueOf("BroadcastID", held(message.BroadcastID))),
		fields: []field{
			fieldOf("Status", message.Status != ""),
			fieldOf("From", message.From != ""),
			fieldOf("Subject", message.Subject != ""),
			fieldOf("Tag", message.Tag != nil),
			fieldOf("Metadata", message.Metadata != nil),
			fieldOf("SubmittedAt", !message.SubmittedAt.IsZero()),
			fieldOf("Test", message.Test),
			fieldOf("Recipients", message.Recipients != nil),
			fieldOf("Suppressed", message.Suppressed != nil),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (recipient SuppressedMessageRecipient) Format(state fmt.State, verb rune) {
	recipient.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (recipient SuppressedMessageRecipient) LogValue() slog.Value {
	return recipient.shown().logValue()
}

func (recipient SuppressedMessageRecipient) shown() shown {
	return shown{typeName: "SuppressedMessageRecipient", fields: []field{
		fieldOf("Address", recipient.Address != ""),
		fieldOf("Kind", recipient.Kind != ""),
		fieldOf("Reason", recipient.Reason != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (recipient MessageRecipient) Format(state fmt.State, verb rune) {
	recipient.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (recipient MessageRecipient) LogValue() slog.Value {
	return recipient.shown().logValue()
}

func (recipient MessageRecipient) shown() shown {
	return shown{typeName: "MessageRecipient", fields: []field{
		fieldOf("Address", recipient.Address != ""),
		fieldOf("Kind", recipient.Kind != ""),
		fieldOf("Status", recipient.Status != ""),
		fieldOf("Tracked", recipient.Tracked),
		fieldOf("Opens", recipient.Opens != 0),
		fieldOf("Clicks", recipient.Clicks != 0),
		fieldOf("FirstOpenAt", recipient.FirstOpenAt != nil),
		fieldOf("FirstHumanOpenAt", recipient.FirstHumanOpenAt != nil),
	}}
}
