package sendora

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"time"
)

// TrackingOptOutsResource reads and changes the list of addresses that the
// key's server never tracks, one list for all of its streams. Mail to an
// address on the list goes untracked, and no later open or click of it is
// recorded, from mail already sent too. Each call sends the address in its
// body, so that it never reaches a log that keeps a request's line.
type TrackingOptOutsResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// TrackingOptOutQuery says which page of the addresses that the server
// never tracks [TrackingOptOutsResource.List] returns: how many it holds,
// and where it starts. A query with nothing set is the first page, of 100
// addresses.
type TrackingOptOutQuery struct {
	// Limit sets how many addresses a page holds, from 1 to 1000, and 100
	// when it is 0.
	Limit int64
	// After starts after a page, from the page's Next.
	After string
}

// AddTrackingOptOutRequest is an address that the server is never to track,
// as [TrackingOptOutsResource.Add] takes it.
type AddTrackingOptOutRequest struct {
	// Address is the address never to track.
	Address string `json:"address"`
}

// DeleteTrackingOptOutRequest is an address that the server may track
// again, as [TrackingOptOutsResource.Delete] takes it.
type DeleteTrackingOptOutRequest struct {
	// Address is the address to track again. It finds an entry whose address
	// an erasure left as a keyed hash too.
	Address string `json:"address"`
}

// TrackingOptOutPage is one page of the addresses that the server never
// tracks.
type TrackingOptOutPage struct {
	// TrackingOptOuts holds the page's addresses, newest first.
	TrackingOptOuts []TrackingOptOut `json:"trackingOptOuts"`
	// Next is what the next page's query takes as After, or nil on the last
	// page.
	Next *string `json:"next"`
}

// TrackingOptOut is an address that the server never tracks.
type TrackingOptOut struct {
	// MessageID is the message that the recipient asked from, or nil for an
	// address added by hand, and once that message or the address has gone.
	MessageID *string `json:"messageId"`
	// Address is the address, in lower case, or nil when only a keyed hash
	// of it is left: after an erasure, or when the recipient asked from mail
	// that had left the log.
	Address *string `json:"address"`
	// Source says how the address came onto the list.
	Source TrackingOptOutSource `json:"source"`
	// CreatedAt is when the address was put on the list, in UTC.
	CreatedAt time.Time `json:"createdAt"`
}

// List returns one page of the addresses that the server never tracks,
// newest first. Pass the page's Next as the next query's After, or range
// over [TrackingOptOutsResource.ListAll] instead.
//
// List fails with an error that wraps [ErrInvalidArgument], before any
// request, when the query's After is not UTF-8.
func (resource TrackingOptOutsResource) List(ctx context.Context, query TrackingOptOutQuery,
	options ...CallOption,
) (*TrackingOptOutPage, error) {
	return trackingOptOutPage(ctx, resource.calls(), "TrackingOptOuts.List", query, options)
}

// ListAll returns every address that the server never tracks, newest
// first, starting after the query's After. It fetches a page only when the
// loop reaches it, and none after a break. A page that fails yields its
// error once, with no address, and ends the loop, as does a query that
// fails before any request.
func (resource TrackingOptOutsResource) ListAll(ctx context.Context, query TrackingOptOutQuery,
	options ...CallOption,
) iter.Seq2[*TrackingOptOut, error] {
	calls := resource.calls()

	return pages(query.After, func(after string) (*TrackingOptOutPage, error) {
		page := query
		page.After = after

		return trackingOptOutPage(ctx, calls, "TrackingOptOuts.ListAll", page, options)
	}, func(page *TrackingOptOutPage) ([]TrackingOptOut, *string) {
		return page.TrackingOptOuts, page.Next
	})
}

// Add puts an address on the list, so that the server never tracks it, and
// returns its entry. An address on the list already changes nothing, and
// its entry comes back as it stood, so a repeat is safe. An address that is
// no email address fails with [ErrorCodeInvalidRequest].
//
// Add fails with an error that wraps [ErrInvalidArgument], before any
// request, when the address is not UTF-8.
func (resource TrackingOptOutsResource) Add(ctx context.Context, request AddTrackingOptOutRequest,
	options ...CallOption,
) (*TrackingOptOut, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	added, err := call{operation: "TrackingOptOuts.Add", method: http.MethodPost, route: "/v1/tracking-opt-outs",
		body: body, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TrackingOptOut](ctx, resource.calls(), added)
}

// Delete takes an address off the list, so that its mail can be tracked
// again. Take an address whose Source is [TrackingOptOutSourceRecipient]
// off only after the recipient's new consent. An address that is not on
// the list fails with [ErrorCodeNotFound], as does a delete repeated after
// its answer was lost, since the first took effect.
//
// Delete fails with an error that wraps [ErrInvalidArgument], before any
// request, when the address is not UTF-8.
func (resource TrackingOptOutsResource) Delete(ctx context.Context, request DeleteTrackingOptOutRequest,
	options ...CallOption,
) error {
	body, err := bodyOf(request)
	if err != nil {
		return err
	}

	removed, err := call{operation: "TrackingOptOuts.Delete", method: http.MethodPost,
		route: "/v1/tracking-opt-outs/delete", body: body, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), removed)
}

// Format prints the type alone under every verb.
func (resource TrackingOptOutsResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource TrackingOptOutsResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (TrackingOptOutsResource) shown() shown {
	return shown{typeName: "TrackingOptOutsResource"}
}

func trackingOptOutPage(ctx context.Context, calls caller, operation string, query TrackingOptOutQuery,
	options []CallOption,
) (*TrackingOptOutPage, error) {
	values, err := pageQuery(query.Limit, query.After)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: operation, method: http.MethodGet, route: "/v1/tracking-opt-outs",
		query: values, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TrackingOptOutPage](ctx, calls, request)
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (query TrackingOptOutQuery) Format(state fmt.State, verb rune) {
	query.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (query TrackingOptOutQuery) LogValue() slog.Value {
	return query.shown().logValue()
}

func (query TrackingOptOutQuery) shown() shown {
	return shown{typeName: "TrackingOptOutQuery", fields: []field{
		fieldOf("Limit", query.Limit != 0),
		fieldOf("After", query.After != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request AddTrackingOptOutRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request AddTrackingOptOutRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request AddTrackingOptOutRequest) shown() shown {
	return shown{typeName: "AddTrackingOptOutRequest", fields: []field{fieldOf("Address", request.Address != "")}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request DeleteTrackingOptOutRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request DeleteTrackingOptOutRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request DeleteTrackingOptOutRequest) shown() shown {
	return shown{typeName: "DeleteTrackingOptOutRequest", fields: []field{fieldOf("Address", request.Address != "")}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (page TrackingOptOutPage) Format(state fmt.State, verb rune) {
	page.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (page TrackingOptOutPage) LogValue() slog.Value {
	return page.shown().logValue()
}

func (page TrackingOptOutPage) shown() shown {
	return shown{typeName: "TrackingOptOutPage", fields: []field{
		fieldOf("TrackingOptOuts", page.TrackingOptOuts != nil),
		fieldOf("Next", page.Next != nil),
	}}
}

// Format prints the type, the message's id and the names of the other
// fields set, never their values, under every verb.
func (optOut TrackingOptOut) Format(state fmt.State, verb rune) {
	optOut.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (optOut TrackingOptOut) LogValue() slog.Value {
	return optOut.shown().logValue()
}

func (optOut TrackingOptOut) shown() shown {
	return shown{typeName: "TrackingOptOut", named: ids(valueOf("MessageID", held(optOut.MessageID))), fields: []field{
		fieldOf("Address", optOut.Address != nil),
		fieldOf("Source", optOut.Source != ""),
		fieldOf("CreatedAt", !optOut.CreatedAt.IsZero()),
	}}
}
