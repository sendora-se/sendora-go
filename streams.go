package sendora

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// StreamsResource adds, reads, renames and archives the streams of the key's
// server: the default transactional stream that came with the server, and
// each that the account added. A send names its stream by the stream's id.
type StreamsResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateStreamRequest is a stream to add, as [StreamsResource.Create] takes
// it.
type CreateStreamRequest struct {
	// Kind is what the stream carries. Every account may add a transactional
	// or a broadcast stream. An active account may add an inbound stream to
	// a live server, which has one at a time.
	Kind StreamKind `json:"kind"`
	// Name is the stream's name, from 1 to 100 characters, which no other
	// stream of the server has, archived ones included.
	Name string `json:"name"`
}

// UpdateStreamRequest is a change to a stream, as [StreamsResource.Update]
// takes it: a new name, how long an inbound stream keeps received content,
// or both. A field left at its zero value changes nothing, and the API
// refuses a change that sets nothing.
type UpdateStreamRequest struct {
	// Name renames the stream, from 1 to 100 characters, which no other
	// stream of the server has. Its id stays.
	Name string `json:"name,omitzero"`
	// ContentRetentionDays sets how many days an inbound stream keeps the
	// content of the mail it receives, from 1 to 30.
	ContentRetentionDays int64 `json:"contentRetentionDays,omitzero"`
	// ResetContentRetentionDays puts an inbound stream back to the default of
	// 30 days. A change may not set it and ContentRetentionDays both.
	ResetContentRetentionDays bool `json:"-"`
}

// MessageStream is a stream of the server, as each call of
// [StreamsResource] returns it. A sending stream has a suppression list of
// its own, and an inbound stream an address.
type MessageStream struct {
	// StreamID is the stream's id, which a send names as its StreamID.
	StreamID string `json:"streamId"`
	// Kind is what the stream carries.
	Kind StreamKind `json:"kind"`
	// Name is the stream's name, which no other stream of the server has.
	Name string `json:"name"`
	// IsDefault reports whether a send that names no stream goes on this
	// one. Each server has one default stream, which is transactional and
	// cannot be archived.
	IsDefault bool `json:"isDefault"`
	// CreatedAt is when the stream was added, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// ArchivedAt is when the stream was archived, in UTC, or nil while it
	// takes new messages.
	ArchivedAt *time.Time `json:"archivedAt"`
	// PausedAt is when Sendora paused the stream after complaints, in UTC,
	// or nil when it is not paused. A paused stream takes no messages until
	// Sendora's support resumes it.
	PausedAt *time.Time `json:"pausedAt"`
	// InboundAddress is the address of an inbound stream, whose mail the
	// stream receives, or nil for any other kind.
	InboundAddress *string `json:"inboundAddress"`
	// ContentRetentionDays is how many days an inbound stream keeps the
	// content of the mail it receives, from 1 to 30, or nil for the default
	// of 30 and for any other kind.
	ContentRetentionDays *int64 `json:"contentRetentionDays"`
	// TrackOpens reports whether the opens of the stream's mail are tracked,
	// for each message that sets no TrackOpens of its own. An administrator
	// switches it in the dashboard, and it is false on an inbound stream.
	TrackOpens bool `json:"trackOpens"`
	// TrackLinks reports whether the links of the stream's mail are tracked,
	// as TrackOpens reports for their opens.
	TrackLinks bool `json:"trackLinks"`
}

// StreamList is every stream of the server, as [StreamsResource.List]
// returns it.
type StreamList struct {
	// Streams holds the server's streams, archived ones included, oldest
	// first.
	Streams []MessageStream `json:"streams"`
}

// Create adds a stream to the server, and returns it. A name that another
// stream of the server has fails with [ErrorCodeStreamExists], whose
// [Error.ExistingID] gives that stream, and a second live inbound stream
// with [ErrorCodeInboundStreamExists]. An inbound stream on a test server
// fails with [ErrorCodeStreamKindNotAllowed].
//
// Create is never repeated after a failure that may have taken effect, since
// the repeat could add a second stream. It fails with an error that wraps
// [ErrInvalidArgument], before any request, when a string of the request is
// not UTF-8.
func (resource StreamsResource) Create(ctx context.Context, request CreateStreamRequest, options ...CallOption,
) (*MessageStream, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	created, err := call{operation: "Streams.Create", method: http.MethodPost, route: "/v1/streams",
		body: body}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[MessageStream](ctx, resource.calls(), created)
}

// List returns every stream of the server, archived ones included, oldest
// first.
func (resource StreamsResource) List(ctx context.Context, options ...CallOption) (*StreamList, error) {
	request, err := call{operation: "Streams.List", method: http.MethodGet, route: "/v1/streams",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[StreamList](ctx, resource.calls(), request)
}

// Get returns one stream of the server.
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when streamID is empty, . or .., or not UTF-8.
func (resource StreamsResource) Get(ctx context.Context, streamID string, options ...CallOption,
) (*MessageStream, error) {
	escaped, err := segment("streamID", streamID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Streams.Get", method: http.MethodGet, route: "/v1/streams/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[MessageStream](ctx, resource.calls(), request)
}

// Update renames a stream, or sets how long an inbound stream keeps received
// content, and returns the stream, whose id stays. A name that another
// stream of the server has fails with [ErrorCodeStreamExists], and days on
// a stream that is not inbound with [ErrorCodeInvalidRequest].
//
// Update fails with an error that wraps [ErrInvalidArgument], before any
// request, when streamID is empty, . or .., or not UTF-8, when a string of
// the change is not UTF-8, and when the change sets both
// ContentRetentionDays and ResetContentRetentionDays.
func (resource StreamsResource) Update(ctx context.Context, streamID string, change UpdateStreamRequest,
	options ...CallOption,
) (*MessageStream, error) {
	escaped, err := segment("streamID", streamID)
	if err != nil {
		return nil, err
	}

	written, err := change.written()
	if err != nil {
		return nil, err
	}

	body, err := bodyOf(written)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Streams.Update", method: http.MethodPatch, route: "/v1/streams/{id}",
		ids: []string{escaped}, body: body, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[MessageStream](ctx, resource.calls(), request)
}

// Archive archives a stream, and returns it. From then on the stream takes
// no new messages, and what it holds already is still delivered. An archived
// inbound stream refuses the mail sent to its address, and the server may
// add another. Archiving a stream again changes nothing, and the server's
// default stream fails with [ErrorCodeDefaultStream].
//
// Archive fails with an error that wraps [ErrInvalidArgument], before any
// request, when streamID is empty, . or .., or not UTF-8.
func (resource StreamsResource) Archive(ctx context.Context, streamID string, options ...CallOption,
) (*MessageStream, error) {
	escaped, err := segment("streamID", streamID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Streams.Archive", method: http.MethodPost, route: "/v1/streams/{id}/archive",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[MessageStream](ctx, resource.calls(), request)
}

// Format prints the type alone under every verb.
func (resource StreamsResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource StreamsResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (StreamsResource) shown() shown {
	return shown{typeName: "StreamsResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request CreateStreamRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateStreamRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateStreamRequest) shown() shown {
	return shown{typeName: "CreateStreamRequest", fields: []field{
		fieldOf("Kind", request.Kind != ""),
		fieldOf("Name", request.Name != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (change UpdateStreamRequest) Format(state fmt.State, verb rune) {
	change.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (change UpdateStreamRequest) LogValue() slog.Value {
	return change.shown().logValue()
}

func (change UpdateStreamRequest) shown() shown {
	return shown{typeName: "UpdateStreamRequest", fields: []field{
		fieldOf("Name", change.Name != ""),
		fieldOf("ContentRetentionDays", change.ContentRetentionDays != 0),
		fieldOf("ResetContentRetentionDays", change.ResetContentRetentionDays),
	}}
}

// A change as the API takes it, where a reset sends the null of
// contentRetentionDays.
type streamChange struct {
	UpdateStreamRequest

	ContentRetentionDays any `json:"contentRetentionDays,omitzero"`
}

func (change UpdateStreamRequest) written() (streamChange, error) {
	if change.ResetContentRetentionDays && change.ContentRetentionDays != 0 {
		return streamChange{}, fmt.Errorf("%w: the change sets both ContentRetentionDays and "+
			"ResetContentRetentionDays", ErrInvalidArgument)
	}

	written := streamChange{UpdateStreamRequest: change}
	if change.ContentRetentionDays != 0 {
		written.ContentRetentionDays = change.ContentRetentionDays
	}

	if change.ResetContentRetentionDays {
		written.ContentRetentionDays = jsontext.Value("null")
	}

	return written, nil
}

// Format prints the type, the stream's id and the names of the other fields
// set, never their values, under every verb.
func (stream MessageStream) Format(state fmt.State, verb rune) {
	stream.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (stream MessageStream) LogValue() slog.Value {
	return stream.shown().logValue()
}

func (stream MessageStream) shown() shown {
	return shown{typeName: "MessageStream", named: ids(valueOf("StreamID", stream.StreamID)), fields: []field{
		fieldOf("Kind", stream.Kind != ""),
		fieldOf("Name", stream.Name != ""),
		fieldOf("IsDefault", stream.IsDefault),
		fieldOf("CreatedAt", !stream.CreatedAt.IsZero()),
		fieldOf("ArchivedAt", stream.ArchivedAt != nil),
		fieldOf("PausedAt", stream.PausedAt != nil),
		fieldOf("InboundAddress", stream.InboundAddress != nil),
		fieldOf("ContentRetentionDays", stream.ContentRetentionDays != nil),
		fieldOf("TrackOpens", stream.TrackOpens),
		fieldOf("TrackLinks", stream.TrackLinks),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (list StreamList) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list StreamList) LogValue() slog.Value {
	return list.shown().logValue()
}

func (list StreamList) shown() shown {
	return shown{typeName: "StreamList", fields: []field{fieldOf("Streams", list.Streams != nil)}}
}
