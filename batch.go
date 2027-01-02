package sendora

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// BatchResult is what [EmailResource.SendBatch] returns: a result for each
// message, in the batch's order.
type BatchResult struct {
	// Results holds each message's result, an *AcceptedBatchItem or a
	// *RefusedBatchItem, which a type switch tells apart.
	Results []BatchItem `json:"results"`
}

// BatchItem is the result of one message of a batch: an *AcceptedBatchItem
// or a *RefusedBatchItem. Only this package makes one.
type BatchItem interface {
	batchItem()
}

// AcceptedBatchItem is a message of a batch that the API accepted.
type AcceptedBatchItem struct {
	// MessageID is the message's id, which the message log, its events and
	// the webhooks name.
	MessageID string `json:"messageId"`
	// Status is accepted, which tells the item from a refused one.
	Status string `json:"status"`
	// SubmittedAt is when the API accepted the message, in UTC.
	SubmittedAt time.Time `json:"submittedAt"`
	// Test reports whether the message went to a test server, which
	// delivers nothing.
	Test bool `json:"test"`
	// Suppressed holds the recipients that the message leaves out, as on
	// [AcceptedEmail].
	Suppressed SuppressedRecipients `json:"suppressed"`
	// Index is the message's place in the batch, from 0.
	Index int64 `json:"index"`
	// Replayed reports whether an earlier batch under the same idempotency
	// key sent the message already, so that this one sent nothing.
	Replayed bool `json:"replayed"`
}

// RefusedBatchItem is a message of a batch that the API refused, as a
// single send of it would have been. What only some refusals carry, such as
// the recipients on a suppression list, comes from its methods, each of which
// reports when the item has none, as an [Error]'s do.
type RefusedBatchItem struct {
	// Index is the message's place in the batch, from 0.
	Index int64 `json:"index"`
	// Status is error, which tells the item from an accepted one.
	Status string `json:"status"`
	// Code says why the API refused the message.
	Code ErrorCode `json:"error"`
	// Message says why in words: the API's message, but for
	// ErrorCodeInvalidRequest with issues and for
	// ErrorCodeSubstitutionMissing, whose messages name keys of the
	// customer's own. For those two the SDK writes its own, which shows each
	// such key as <key>, and [RefusedBatchItem.JSON] keeps the API's.
	Message string `json:"message"`

	// A closure, which no printer that reads fields by reflection reaches.
	hidden func() details
}

// One result of a batch, whose status chooses its type. The status may come
// after the item's other keys, so the item is read whole first.
type batchItem struct {
	chosen BatchItem
}

// UnmarshalJSONFrom reads each result by its status: accepted as an
// *AcceptedBatchItem, and error as a *RefusedBatchItem. A status that this
// release does not know fails the read.
func (result *BatchResult) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	var read struct {
		Results []batchItem `json:"results"`
	}

	err := jsonv2.UnmarshalDecode(decoder, &read)
	if err != nil {
		return err //nolint:wrapcheck // v2 gives its own error the place where it found the fault
	}

	var results []BatchItem
	for _, item := range read.Results {
		results = append(results, item.chosen)
	}

	result.Results = results

	return nil
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (result BatchResult) Format(state fmt.State, verb rune) {
	result.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (result BatchResult) LogValue() slog.Value {
	return result.shown().logValue()
}

func (result BatchResult) shown() shown {
	return shown{typeName: "BatchResult", fields: []field{fieldOf("Results", result.Results != nil)}}
}

// Format prints the type, the message's id and the names of the other
// fields set, never their values, under every verb.
func (item AcceptedBatchItem) Format(state fmt.State, verb rune) {
	item.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (item AcceptedBatchItem) LogValue() slog.Value {
	return item.shown().logValue()
}

func (*AcceptedBatchItem) batchItem() {}

func (item AcceptedBatchItem) shown() shown {
	return shown{typeName: "AcceptedBatchItem", named: ids(valueOf("MessageID", item.MessageID)), fields: []field{
		fieldOf("Status", item.Status != ""),
		fieldOf("SubmittedAt", !item.SubmittedAt.IsZero()),
		fieldOf("Test", item.Test),
		fieldOf("Suppressed", item.Suppressed != SuppressedRecipients{}),
		fieldOf("Index", item.Index != 0),
		fieldOf("Replayed", item.Replayed),
	}}
}

// RetryAfter returns how long to wait before sending the message again, on
// [ErrorCodeRateLimited]. A wait longer than a time.Duration holds is the
// longest one.
func (item RefusedBatchItem) RetryAfter() (time.Duration, bool) {
	seconds, ok := item.details().fields.whole("retryAfter")
	if !ok {
		return 0, false
	}

	return waitOf(seconds), true
}

// Scope returns whose limit or cap refused the message, on
// [ErrorCodeRateLimited], [ErrorCodeDailyCapReached] and
// [ErrorCodeMonthlyCapReached].
func (item RefusedBatchItem) Scope() (LimitScope, bool) {
	scope, ok := item.details().fields.text("scope")

	return LimitScope(scope), ok
}

// Limit returns the emails a minute that the limit allows, on
// [ErrorCodeRateLimited].
func (item RefusedBatchItem) Limit() (int64, bool) {
	return item.details().fields.whole("limit")
}

// Cap returns the daily or the monthly cap, on [ErrorCodeDailyCapReached]
// and [ErrorCodeMonthlyCapReached].
func (item RefusedBatchItem) Cap() (int64, bool) {
	return item.details().fields.whole("cap")
}

// Used returns how much of the cap is used, on [ErrorCodeDailyCapReached]
// and [ErrorCodeMonthlyCapReached].
func (item RefusedBatchItem) Used() (int64, bool) {
	return item.details().fields.whole("used")
}

// ResetsAt returns when the day's or the month's count starts again, in
// UTC, on [ErrorCodeDailyCapReached] and [ErrorCodeMonthlyCapReached].
func (item RefusedBatchItem) ResetsAt() (time.Time, bool) {
	return item.details().fields.timeAt("resetsAt")
}

// StreamID returns the stream whose suppression list holds the recipients,
// on [ErrorCodeRecipientSuppressed] alone.
func (item RefusedBatchItem) StreamID() (string, bool) {
	if item.Code != ErrorCodeRecipientSuppressed {
		return "", false
	}

	return item.details().fields.text("streamId")
}

// Issues returns each field of the message that failed validation, on
// [ErrorCodeInvalidRequest], in the API's order. A path can name a key of
// the customer's own, which the message shows as <key>.
func (item RefusedBatchItem) Issues() []ValidationIssue {
	return item.details().fields.issues()
}

// SuppressedRecipients returns the recipients, every one on the suppression
// list, on [ErrorCodeRecipientSuppressed], whatever their reason, in the
// API's order.
func (item RefusedBatchItem) SuppressedRecipients() []SuppressedRecipient {
	return item.details().fields.suppressed()
}

// Addresses returns the simulator's addresses that a live server refused,
// on [ErrorCodeTestAddressOnLiveServer].
func (item RefusedBatchItem) Addresses() []string {
	return item.details().fields.texts("addresses")
}

// JSON returns the API's item as it came, its own message and any key newer
// than this release included, or nil for an item that no answer gave.
func (item RefusedBatchItem) JSON() []byte {
	return bytes.Clone(item.details().json)
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (item RefusedBatchItem) Format(state fmt.State, verb rune) {
	item.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (item RefusedBatchItem) LogValue() slog.Value {
	return item.shown().logValue()
}

func (*RefusedBatchItem) batchItem() {}

// The item keeps the API's JSON, and writes its own message where the
// API's names keys of the customer's own.
func (item *RefusedBatchItem) carrying(fields refusalFields, raw jsontext.Value) *RefusedBatchItem {
	if own, ok := ownMessage(item.Code, fields); ok {
		item.Message = own
	}

	found := details{fields: fields, json: bytes.Clone(raw)}
	item.hidden = func() details { return found }

	return item
}

// A literal leaves the closure nil.
func (item RefusedBatchItem) details() details {
	if item.hidden == nil {
		return details{}
	}

	return item.hidden()
}

func (item RefusedBatchItem) shown() shown {
	return shown{typeName: "RefusedBatchItem", fields: []field{
		fieldOf("Index", item.Index != 0),
		fieldOf("Status", item.Status != ""),
		fieldOf("Code", item.Code != ""),
		fieldOf("Message", item.Message != ""),
	}}
}

func (item *batchItem) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	raw, err := decoder.ReadValue()
	if err != nil {
		return err //nolint:wrapcheck // v2 gives its own error the place where it found the fault
	}

	fields, _ := objectOf(raw)
	status, _ := fields.text("status")

	switch status {
	case "accepted":
		accepted := &AcceptedBatchItem{}
		err = jsonv2.Unmarshal(raw, accepted, decoder.Options())
		item.chosen = accepted
	case "error":
		refused := &RefusedBatchItem{}
		// The methods read the keys that only some refusals carry, so the
		// item takes every name, even where the tests against the real API
		// make a read fail on a name that no field has.
		err = jsonv2.Unmarshal(raw, refused, decoder.Options(), jsonv2.RejectUnknownMembers(false))
		item.chosen = refused.carrying(fields, raw)
	default:
		// No type of this release takes the status, so v2 names the one
		// that stands in for the item.
		err = &jsonv2.SemanticError{}
	}

	return placed(err, decoder, raw)
}

// v2 read the item alone, so an error's place is within the item, which the
// decoder has just read.
func placed(err error, decoder *jsontext.Decoder, item jsontext.Value) error {
	within, ok := errors.AsType[*jsonv2.SemanticError](err)
	if !ok {
		return err
	}

	return &jsonv2.SemanticError{
		JSONPointer: decoder.StackPointer() + within.JSONPointer,
		ByteOffset:  decoder.InputOffset() - int64(len(item)) + within.ByteOffset,
		GoType:      within.GoType,
		Err:         within.Err,
	}
}
