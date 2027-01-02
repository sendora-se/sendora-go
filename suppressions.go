package sendora

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"
)

// SuppressionsResource reads and lifts the suppression lists of the key's
// server: the addresses that a stream no longer sends to, one list for each
// sending stream. A message leaves out each of them, and is refused with
// [ErrorCodeRecipientSuppressed] if it has no other recipient.
type SuppressionsResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// SuppressionQuery says which stream's suppression list
// [SuppressionsResource.List] reads, and which page of it. A query with
// nothing set is the first page of the default stream's list, of 100
// addresses.
type SuppressionQuery struct {
	// StreamID reads the list of a sending stream of the server, and the
	// default stream's when it is empty.
	StreamID string
	// Limit sets how many addresses a page holds, from 1 to 1000, and 100
	// when it is 0.
	Limit int64
	// After starts after a page, from the page's Next.
	After string
}

// DeleteSuppressionRequest is an address to lift from a stream's
// suppression list, as [SuppressionsResource.Delete] takes it.
type DeleteSuppressionRequest struct {
	// Address is the address that the stream may send to again.
	Address string `json:"address"`
	// StreamID names the sending stream whose list holds the address, and
	// the default stream when it is empty.
	StreamID string `json:"streamId,omitzero"`
}

// SuppressionPage is one page of a stream's suppression list.
type SuppressionPage struct {
	// Suppressions holds the page's addresses, newest first.
	Suppressions []Suppression `json:"suppressions"`
	// Next is what the next page's query takes as After, or nil on the last
	// page.
	Next *string `json:"next"`
}

// Suppression is an address that a stream of the server no longer sends to.
type Suppression struct {
	// StreamID is the stream whose list holds the address.
	StreamID string `json:"streamId"`
	// MessageID is the message that bounced, or that the recipient reported
	// as spam or unsubscribed from. It is nil for an address that no message
	// put on the list, and once the message has left the log or the recipient
	// is erased.
	MessageID *string `json:"messageId"`
	// Address is the address, in lower case.
	Address string `json:"address"`
	// Reason says why the list holds the address. [SuppressionsResource.Delete]
	// lifts a hard bounce or an address added by hand, and only Sendora's
	// support lifts a spam complaint or an unsubscribe.
	Reason SuppressionReason `json:"reason"`
	// CreatedAt is when the address was put on the list, or when the
	// recipient's spam complaint or unsubscribe replaced a hard bounce or an
	// address added by hand, in UTC.
	CreatedAt time.Time `json:"createdAt"`
}

// List returns one page of a stream's suppression list, newest first: its
// hard bounces, spam complaints, unsubscribes and addresses added by hand.
// It is the default stream's list unless the query names another stream.
// Pass the page's Next as the next query's After, or range over
// [SuppressionsResource.ListAll] instead.
//
// A StreamID that names no stream of the server fails with
// [ErrorCodeStreamNotFound], and one of an inbound stream, which has no
// list, with [ErrorCodeStreamNotSendable].
//
// List fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of the query is not UTF-8.
func (resource SuppressionsResource) List(ctx context.Context, query SuppressionQuery, options ...CallOption,
) (*SuppressionPage, error) {
	return suppressionPage(ctx, resource.calls(), "Suppressions.List", query, options)
}

// ListAll returns every address on a stream's suppression list, newest
// first, starting after the query's After. It fetches a page only when the
// loop reaches it, and none after a break. A page that fails yields its
// error once, with no address, and ends the loop, as does a query that
// fails before any request.
func (resource SuppressionsResource) ListAll(ctx context.Context, query SuppressionQuery, options ...CallOption,
) iter.Seq2[*Suppression, error] {
	calls := resource.calls()

	return pages(query.After, func(after string) (*SuppressionPage, error) {
		page := query
		page.After = after

		return suppressionPage(ctx, calls, "Suppressions.ListAll", page, options)
	}, func(page *SuppressionPage) ([]Suppression, *string) {
		return page.Suppressions, page.Next
	})
}

// Delete lifts a hard bounce or an address added by hand from a stream's
// suppression list, so that the server may send to the address on that
// stream again. It is the default stream's list unless the request names
// another stream. A StreamID that names no stream of the server, or an
// inbound one, fails as [SuppressionsResource.List] says.
//
// Lifting a spam complaint fails with [ErrorCodeSpamComplaintLocked], and
// lifting an unsubscribe with [ErrorCodeUnsubscribeLocked], since only
// Sendora's support lifts either, at the recipient's own request. An
// address that is not on the list fails with [ErrorCodeNotFound], as does a
// delete repeated after its answer was lost, since the first took effect.
//
// Delete fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of the request is not UTF-8.
func (resource SuppressionsResource) Delete(ctx context.Context, request DeleteSuppressionRequest,
	options ...CallOption,
) error {
	body, err := bodyOf(request)
	if err != nil {
		return err
	}

	lifted, err := call{operation: "Suppressions.Delete", method: http.MethodPost, route: "/v1/suppressions/delete",
		body: body, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), lifted)
}

// Format prints the type alone under every verb.
func (resource SuppressionsResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource SuppressionsResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (SuppressionsResource) shown() shown {
	return shown{typeName: "SuppressionsResource"}
}

func suppressionPage(ctx context.Context, calls caller, operation string, query SuppressionQuery,
	options []CallOption,
) (*SuppressionPage, error) {
	values, err := query.values()
	if err != nil {
		return nil, err
	}

	request, err := call{operation: operation, method: http.MethodGet, route: "/v1/suppressions", query: values,
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[SuppressionPage](ctx, calls, request)
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (query SuppressionQuery) Format(state fmt.State, verb rune) {
	query.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (query SuppressionQuery) LogValue() slog.Value {
	return query.shown().logValue()
}

func (query SuppressionQuery) shown() shown {
	return shown{typeName: "SuppressionQuery", fields: []field{
		fieldOf("StreamID", query.StreamID != ""),
		fieldOf("Limit", query.Limit != 0),
		fieldOf("After", query.After != ""),
	}}
}

// The query as the API takes it, each field at its zero value left out. A
// stream's id that is not UTF-8 fails it as an after does.
func (query SuppressionQuery) values() (url.Values, error) {
	if !utf8.ValidString(query.StreamID) {
		return nil, fmt.Errorf("%w: the query's StreamID is not valid UTF-8", ErrInvalidArgument)
	}

	values, err := pageQuery(query.Limit, query.After)
	if err != nil {
		return nil, err
	}

	if query.StreamID != "" {
		values.Set("streamId", query.StreamID)
	}

	return values, nil
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request DeleteSuppressionRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request DeleteSuppressionRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request DeleteSuppressionRequest) shown() shown {
	return shown{typeName: "DeleteSuppressionRequest", fields: []field{
		fieldOf("Address", request.Address != ""),
		fieldOf("StreamID", request.StreamID != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (page SuppressionPage) Format(state fmt.State, verb rune) {
	page.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (page SuppressionPage) LogValue() slog.Value {
	return page.shown().logValue()
}

func (page SuppressionPage) shown() shown {
	return shown{typeName: "SuppressionPage", fields: []field{
		fieldOf("Suppressions", page.Suppressions != nil),
		fieldOf("Next", page.Next != nil),
	}}
}

// Format prints the type, the ids of the stream and the message and the
// names of the other fields set, never their values, under every verb.
func (suppression Suppression) Format(state fmt.State, verb rune) {
	suppression.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (suppression Suppression) LogValue() slog.Value {
	return suppression.shown().logValue()
}

func (suppression Suppression) shown() shown {
	return shown{
		typeName: "Suppression",
		named:    ids(valueOf("StreamID", suppression.StreamID), valueOf("MessageID", held(suppression.MessageID))),
		fields: []field{
			fieldOf("Address", suppression.Address != ""),
			fieldOf("Reason", suppression.Reason != ""),
			fieldOf("CreatedAt", !suppression.CreatedAt.IsZero()),
		},
	}
}
