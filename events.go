package sendora

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"sendora.se/go/sendora/internal/json"
)

// Event is an event that a webhook receives, which [VerifyWebhook] returns.
// It is one of the package's event types, such as a *DeliveredEvent or a
// *BouncedEvent, which a type switch tells apart:
//
//	switch event := event.(type) {
//	case *sendora.BouncedEvent:
//		if event.Details.Hard {
//			markUndeliverable(event.Recipient)
//		}
//	default:
//		// every other event, and those newer than this release
//	}
//
// A newer release adds events, so give the switch a default. An event that
// this release does not know, or whose body it cannot read, is an
// *UnknownEvent. Only this package makes an Event, or a struct that embeds
// one of its event types.
type Event interface {
	// Info returns what every event carries: its delivery's id, the attempt
	// and the event's name.
	Info() *EventInfo

	event()
}

// MessageEvent is an event about one message to one recipient, such as a
// *DeliveredEvent, so that one case of a type switch takes them all:
//
//	case sendora.MessageEvent:
//		log.Printf("message %s: %s", event.Message().MessageID, event.Info().Event)
//
// Only this package makes one, or a struct that embeds one of its event
// types.
type MessageEvent interface {
	Event
	// Message returns what every event about a message carries, such as the
	// message's id and its recipient.
	Message() *MessageInfo

	messageEvent()
}

// EventInfo is what every event carries, which each event type embeds.
type EventInfo struct {
	// ID is the delivery's id, the same on every attempt at it. A delivery
	// can arrive more than once, so key what it does on its ID.
	ID string `json:"id"`
	// Attempt counts the attempts at the delivery, from 1.
	Attempt int64 `json:"attempt"`
	// Event is the event's name as Sendora sent it, such as bounced.
	Event string `json:"event"`
}

// MessageInfo is what every event about a message carries, which each
// event type of a [MessageEvent] embeds.
type MessageInfo struct {
	// MessageID is the id of the message that the event is about.
	MessageID string `json:"messageId"`
	// ServerID is the server that sent the message.
	ServerID string `json:"serverId"`
	// StreamID is the stream that the message went on.
	StreamID string `json:"streamId"`
	// BroadcastID is the broadcast that the message is part of, or nil for a
	// message sent on its own.
	BroadcastID *string `json:"broadcastId"`
	// Recipient is the address that the event is about.
	Recipient string `json:"recipient"`
	// OccurredAt is when it happened, in UTC.
	OccurredAt time.Time `json:"occurredAt"`
	// Tag is the tag that the message was sent with, or nil for none.
	Tag *string `json:"tag"`
	// Metadata is the metadata that the message was sent with.
	Metadata map[string]string `json:"metadata"`
	// Test reports whether a test server sent the message, so that the event
	// was simulated and nothing reached the recipient.
	Test bool `json:"test"`
}

// UnknownEvent is an event that this release does not know, or one whose
// body it cannot read, which a newer release reads into a type of its own.
// Its signature verified, so it came from Sendora.
type UnknownEvent struct {
	EventInfo

	// JSON is the event's body as it came.
	JSON []byte `json:"-"`
}

// Info returns the info itself, which the event that embeds it holds.
func (info *EventInfo) Info() *EventInfo {
	return info
}

// Message returns the info itself, which the event that embeds it holds.
func (info *MessageInfo) Message() *MessageInfo {
	return info
}

// Format prints the type, the delivery's id and the names of the other
// fields set, never their values, under every verb.
func (info EventInfo) Format(state fmt.State, verb rune) {
	info.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (info EventInfo) LogValue() slog.Value {
	return info.shown().logValue()
}

// Format prints the type, the ids of the message, its server, its stream
// and its broadcast, and the names of the other fields set, never their
// values, under every verb.
func (info MessageInfo) Format(state fmt.State, verb rune) {
	info.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (info MessageInfo) LogValue() slog.Value {
	return info.shown().logValue()
}

// Format prints the type, the delivery's id and the names of the other
// fields set, never their values, under every verb.
func (event UnknownEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event UnknownEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*UnknownEvent) event() {}

func (info EventInfo) shown() shown {
	return shown{typeName: "EventInfo", named: info.shownIDs(), fields: info.shownFields()}
}

func (info EventInfo) shownIDs() []namedValue {
	return ids(valueOf("ID", info.ID))
}

func (info EventInfo) shownFields() []field {
	return []field{fieldOf("Attempt", info.Attempt != 0), fieldOf("Event", info.Event != "")}
}

func (info MessageInfo) shown() shown {
	return shown{typeName: "MessageInfo", named: info.shownIDs(), fields: info.shownFields()}
}

func (info MessageInfo) shownIDs() []namedValue {
	return ids(valueOf("MessageID", info.MessageID), valueOf("ServerID", info.ServerID),
		valueOf("StreamID", info.StreamID), valueOf("BroadcastID", held(info.BroadcastID)))
}

func (info MessageInfo) shownFields() []field {
	return []field{
		fieldOf("Recipient", info.Recipient != ""),
		fieldOf("OccurredAt", !info.OccurredAt.IsZero()),
		fieldOf("Tag", info.Tag != nil),
		fieldOf("Metadata", info.Metadata != nil),
		fieldOf("Test", info.Test),
	}
}

func (event UnknownEvent) shown() shown {
	return shown{typeName: "UnknownEvent", named: event.shownIDs(), fields: append(event.shownFields(),
		fieldOf("JSON", event.JSON != nil))}
}

func messageEventShown(typeName string, info EventInfo, message MessageInfo, own ...field) shown {
	return shown{
		typeName: typeName,
		named:    slices.Concat(info.shownIDs(), message.shownIDs()),
		fields:   slices.Concat(info.shownFields(), message.shownFields(), own),
	}
}

// A body that this release cannot read is an *UnknownEvent, not a refusal:
// its signature shows that Sendora sent it, and a refusal would fail its
// delivery until Sendora gave up.
func eventOf(body []byte) (Event, *Error) {
	// v2 keeps the keys that it read before a fault, such as a body cut
	// short.
	fields, isObject := objectOf(body)
	name, hasName := fields.text("event")
	deliveryID, hasID := fields.text("id")

	attempt, hasAttempt := attemptOf(fields["attempt"])
	if !isObject || !hasName || !hasID || !hasAttempt {
		return nil, &Error{Code: ErrorCodeUnexpectedResponse, Message: "The body is signed but is not an event."}
	}

	if read, known := eventReaders()[WebhookEventName(name)]; known {
		if event := read(body); event != nil {
			return event, nil
		}
	}

	return &UnknownEvent{ID: deliveryID, Attempt: attempt, Event: name, JSON: bytes.Clone(body)}, nil
}

// A whole number, which JSON's null is not, though v2 reads null as 0.
func attemptOf(raw jsontext.Value) (int64, bool) {
	var attempt int64

	return attempt, raw.Kind() == jsontext.KindNumber && json.Read(raw, &attempt) == nil
}

func eventReaders() map[WebhookEventName]func(body []byte) Event {
	return map[WebhookEventName]func(body []byte) Event{
		WebhookEventNameDelivered:         readEvent[DeliveredEvent],
		WebhookEventNameBounced:           readEvent[BouncedEvent],
		WebhookEventNameDeferred:          readEvent[DeferredEvent],
		WebhookEventNameSpamComplaint:     readEvent[SpamComplaintEvent],
		WebhookEventNameUnsubscribed:      readEvent[UnsubscribedEvent],
		WebhookEventNameOpened:            readEvent[OpenedEvent],
		WebhookEventNameClicked:           readEvent[ClickedEvent],
		WebhookEventNameTrackingOptedOut:  readEvent[TrackingOptedOutEvent],
		WebhookEventNameCapWarning:        readEvent[CapWarningEvent],
		WebhookEventNameCapReached:        readEvent[CapReachedEvent],
		WebhookEventNameInbound:           readEvent[InboundEvent],
		WebhookEventNameInboundCapWarning: readEvent[InboundCapWarningEvent],
		WebhookEventNameInboundCapReached: readEvent[InboundCapReachedEvent],
	}
}

// The body read into an event of the type, or nil when it does not read.
func readEvent[E any, P interface {
	*E
	Event
}](body []byte) Event {
	var event E

	if json.Read(body, &event) != nil {
		return nil
	}

	return P(&event)
}
