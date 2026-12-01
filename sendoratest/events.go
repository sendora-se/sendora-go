package sendoratest

import (
	"maps"
	"strconv"
	"time"
	"uuid"

	"sendora.se/go/sendora"
)

// EventOption changes one field of the event that [EventJSON] returns,
// where the event has it, and no other. Only this package makes one.
type EventOption interface {
	applyTo(event sendora.Event)
}

type eventOption func(event sendora.Event)

// EventJSON returns the JSON of an event as Sendora delivers it to a
// webhook: the API reference's example of the event, with a new id each
// time and each option applied. A received message's example carries its
// content, unless [WithoutContent] asks for the form that a webhook gets by
// reference.
//
// Post it to the program's own handler with [WebhookRequest]:
//
//	body := sendoratest.EventJSON(sendora.WebhookEventNameBounced,
//		sendoratest.WithRecipient("anna@example.com"))
//	request := sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
//
// EventJSON panics for an event that this release has no example of, for a
// nil option, and for a string of an option that is not UTF-8.
func EventJSON(name sendora.WebhookEventName, options ...EventOption) []byte {
	read, known := eventReaders()[name]
	if !known {
		panic("sendoratest: EventJSON has no example of the event " + strconv.Quote(string(name)))
	}

	event := read(eventExamples()[name])
	event.Info().ID = uuid.NewV4().String()

	for _, option := range options {
		if option == nil {
			panic("sendoratest: the options of EventJSON hold a nil EventOption")
		}

		option.applyTo(event)
	}

	return written(event)
}

// WithRecipient sets the recipient of an event about a message, such as
// sendora.WebhookEventNameBounced.
func WithRecipient(address string) EventOption {
	return eventOption(func(event sendora.Event) {
		if message, ok := event.(sendora.MessageEvent); ok {
			message.Message().Recipient = address
		}
	})
}

// WithMessageID sets the id of the message that an event about a message
// names, such as the id that a send through a [Server] returned.
func WithMessageID(id string) EventOption {
	return eventOption(func(event sendora.Event) {
		if message, ok := event.(sendora.MessageEvent); ok {
			message.Message().MessageID = id
		}
	})
}

// WithMetadata sets the metadata that an event about a message carries,
// which the message was sent with.
func WithMetadata(metadata map[string]string) EventOption {
	return eventOption(func(event sendora.Event) {
		if message, ok := event.(sendora.MessageEvent); ok {
			message.Message().Metadata = maps.Clone(metadata)
		}
	})
}

// WithOccurredAt sets when the event happened, on an event about a message
// and on an event of a cap. Sendora writes the time in UTC, to the
// millisecond.
func WithOccurredAt(occurred time.Time) EventOption {
	return eventOption(func(event sendora.Event) {
		switch event := event.(type) {
		case sendora.MessageEvent:
			event.Message().OccurredAt = occurred
		case *sendora.CapWarningEvent:
			event.OccurredAt = occurred
		case *sendora.CapReachedEvent:
			event.OccurredAt = occurred
		case *sendora.InboundCapWarningEvent:
			event.OccurredAt = occurred
		case *sendora.InboundCapReachedEvent:
			event.OccurredAt = occurred
		}
	})
}

// WithSoftBounce makes a bounce soft: its details say that the address did
// not go on the stream's suppression list. The example's bounce is hard.
func WithSoftBounce() EventOption {
	return eventOption(func(event sendora.Event) {
		if bounced, ok := event.(*sendora.BouncedEvent); ok {
			bounced.Details.Hard = false
		}
	})
}

// WithoutContent gives a received message's event without its content, as
// a webhook whose InboundContent is sendora.InboundContentReference gets it.
func WithoutContent() EventOption {
	return eventOption(func(event sendora.Event) {
		if inbound, ok := event.(*sendora.InboundEvent); ok {
			inbound.Content = nil
		}
	})
}

func (change eventOption) applyTo(event sendora.Event) {
	change(event)
}

func eventReaders() map[sendora.WebhookEventName]func(example string) sendora.Event {
	return map[sendora.WebhookEventName]func(string) sendora.Event{
		sendora.WebhookEventNameDelivered:         readEvent[sendora.DeliveredEvent],
		sendora.WebhookEventNameBounced:           readEvent[sendora.BouncedEvent],
		sendora.WebhookEventNameDeferred:          readEvent[sendora.DeferredEvent],
		sendora.WebhookEventNameSpamComplaint:     readEvent[sendora.SpamComplaintEvent],
		sendora.WebhookEventNameUnsubscribed:      readEvent[sendora.UnsubscribedEvent],
		sendora.WebhookEventNameOpened:            readEvent[sendora.OpenedEvent],
		sendora.WebhookEventNameClicked:           readEvent[sendora.ClickedEvent],
		sendora.WebhookEventNameTrackingOptedOut:  readEvent[sendora.TrackingOptedOutEvent],
		sendora.WebhookEventNameCapWarning:        readEvent[sendora.CapWarningEvent],
		sendora.WebhookEventNameCapReached:        readEvent[sendora.CapReachedEvent],
		sendora.WebhookEventNameInbound:           readEvent[sendora.InboundEvent],
		sendora.WebhookEventNameInboundCapWarning: readEvent[sendora.InboundCapWarningEvent],
		sendora.WebhookEventNameInboundCapReached: readEvent[sendora.InboundCapReachedEvent],
	}
}

func readEvent[E any, P interface {
	*E
	sendora.Event
}](example string) sendora.Event {
	return P(readExample[E](example))
}
