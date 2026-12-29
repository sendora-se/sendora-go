package sendora

import (
	"fmt"
	"log/slog"
)

// DeliveredEvent is the delivered event: the receiver accepted a message for
// its recipient.
type DeliveredEvent struct {
	EventInfo
	MessageInfo

	// Details holds what the receiver answered.
	Details DeliveredDetails `json:"details"`
}

// DeliveredDetails is what the receiver answered a delivered message.
type DeliveredDetails struct {
	// Code is the SMTP status that the receiver answered, or nil when it gave
	// none.
	Code *int64 `json:"code"`
	// Response is the receiver's answer in words, or nil when it gave none.
	Response *string `json:"response"`
}

// BouncedEvent is the bounced event: the receiver refused a message for
// good, or Sendora gave up on it. Sendora gives up, for example, when it
// finds no mail server for the domain, when the message expires, or when a
// fault at Sendora keeps the message from leaving (SendoraFailure).
type BouncedEvent struct {
	EventInfo
	MessageInfo

	// Details holds why the message bounced, and whether it was a hard bounce.
	Details BouncedDetails `json:"details"`
}

// BouncedDetails is why a message bounced.
type BouncedDetails struct {
	// Code is the SMTP status code that came with Response: the receiver's,
	// or that of Sendora's mail server where it wrote the text. It is nil
	// when there was none.
	Code *int64 `json:"code"`
	// Response is the receiver's reply. When it gave none, as when its server
	// did not answer, Sendora or its mail server wrote the text. It is nil
	// when there is no text.
	Response *string `json:"response"`
	// Classification is how the bounce was classified, such as
	// InvalidRecipient, or SendoraFailure when the message never left
	// Sendora. It is nil when Sendora cannot tell.
	Classification *string `json:"classification"`
	// Hard reports whether it was a hard bounce. That puts the address on the
	// stream's suppression list, unless the bounce came in before the address
	// was lifted from the list.
	Hard bool `json:"hard"`
	// Expired reports whether the message expired after repeated deferrals,
	// rather than being refused.
	Expired bool `json:"expired"`
}

// DeferredEvent is the deferred event: a message waits, and Sendora tries
// again on its own. The receiver asked for that, its server did not answer,
// or Sendora holds the message back for a while. Several may follow.
type DeferredEvent struct {
	EventInfo
	MessageInfo

	// Details holds why the message waits.
	Details DeferredDetails `json:"details"`
}

// DeferredDetails is why a message waits.
type DeferredDetails struct {
	// Code is the SMTP status code that came with Response: the receiver's,
	// or that of Sendora's mail server where it wrote the text. It is nil
	// when there was none.
	Code *int64 `json:"code"`
	// Response is the receiver's reply. When it gave none, as when its server
	// did not answer, Sendora or its mail server wrote the text. It is nil
	// when there is no text.
	Response *string `json:"response"`
}

// SpamComplaintEvent is the spam_complaint event: the recipient reported a
// message as spam. Only Sendora's support lifts the suppression that
// follows.
type SpamComplaintEvent struct {
	EventInfo
	MessageInfo

	// Details holds what the receiver reported.
	Details SpamComplaintDetails `json:"details"`
}

// SpamComplaintDetails is what the receiver reported of a spam complaint.
type SpamComplaintDetails struct {
	// FeedbackType is the kind of feedback that the receiver reported, such
	// as abuse, or nil when it gave none.
	FeedbackType *string `json:"feedbackType"`
}

// UnsubscribedEvent is the unsubscribed event: the recipient unsubscribed
// from a broadcast stream. Only Sendora's support lifts the suppression that
// follows.
type UnsubscribedEvent struct {
	EventInfo
	MessageInfo

	// Details holds how the recipient unsubscribed.
	Details UnsubscribedDetails `json:"details"`
}

// UnsubscribedDetails is how a recipient unsubscribed.
type UnsubscribedDetails struct {
	// Source says whether it was through the message's link or the mail
	// program's own button.
	Source UnsubscribeSource `json:"source"`
}

// OpenedEvent is the opened event: a tracked copy of a message was opened,
// by a person or a machine, which Details.Automated tells. A webhook takes
// it only when it lists it.
type OpenedEvent struct {
	EventInfo
	MessageInfo

	// Details holds what tracking saw of the open.
	Details OpenedDetails `json:"details"`
}

// OpenedDetails is what tracking saw of an open.
type OpenedDetails struct {
	// Automated says whether a machine rather than a person opened it.
	Automated TrackingAutomated `json:"automated"`
	// Agent is the proxy or machine that the open came through, or nil where
	// Sendora does not know one.
	Agent *TrackingAgent `json:"agent"`
	// Reasons says why it was labelled a machine's.
	Reasons []TrackingReason `json:"reasons"`
	// Client is the mail program that it came from, or nil where Sendora
	// does not know it.
	Client *TrackingClient `json:"client"`
	// Device is the kind of device that it came from, or nil where Sendora
	// does not know it.
	Device *TrackingDevice `json:"device"`
	// First reports whether it is the recipient's first open of the message.
	First bool `json:"first"`
	// FirstHuman reports whether it is the recipient's first open of the
	// message that was likely a person's.
	FirstHuman bool `json:"firstHuman"`
}

// ClickedEvent is the clicked event: a tracked link of a message was
// followed, by a person or a machine, which Details.Automated tells. A
// webhook takes it only when it lists it.
type ClickedEvent struct {
	EventInfo
	MessageInfo

	// Details holds what tracking saw of the click, and the link.
	Details ClickedDetails `json:"details"`
}

// ClickedDetails is what tracking saw of a click, and the link that it
// followed.
type ClickedDetails struct {
	// Automated says whether a machine rather than a person followed it.
	Automated TrackingAutomated `json:"automated"`
	// Agent is the proxy or machine that the click came through, or nil
	// where Sendora does not know one.
	Agent *TrackingAgent `json:"agent"`
	// Reasons says why it was labelled a machine's.
	Reasons []TrackingReason `json:"reasons"`
	// Client is the mail program that it came from, or nil where Sendora
	// does not know it.
	Client *TrackingClient `json:"client"`
	// Device is the kind of device that it came from, or nil where Sendora
	// does not know it.
	Device *TrackingDevice `json:"device"`
	// First reports whether it is the recipient's first click in the message.
	First bool `json:"first"`
	// FirstHuman reports whether it is the recipient's first click in the
	// message that was likely a person's.
	FirstHuman bool `json:"firstHuman"`
	// Link is the link that was followed.
	Link TrackedLink `json:"link"`
}

// TrackingOptedOutEvent is the tracking_opted_out event: the recipient
// asked not to be tracked, so the address is on the server's list of
// addresses that it never tracks.
type TrackingOptedOutEvent struct {
	EventInfo
	MessageInfo
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event DeliveredEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event DeliveredEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*DeliveredEvent) event() {}

func (*DeliveredEvent) messageEvent() {}

func (event DeliveredEvent) shown() shown {
	return messageEventShown("DeliveredEvent", event.EventInfo, event.MessageInfo,
		fieldOf("Details", event.Details.shown().set() != nil))
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (details DeliveredDetails) Format(state fmt.State, verb rune) {
	details.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (details DeliveredDetails) LogValue() slog.Value {
	return details.shown().logValue()
}

func (details DeliveredDetails) shown() shown {
	return shown{typeName: "DeliveredDetails", fields: []field{
		fieldOf("Code", details.Code != nil),
		fieldOf("Response", details.Response != nil),
	}}
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event BouncedEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event BouncedEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*BouncedEvent) event() {}

func (*BouncedEvent) messageEvent() {}

func (event BouncedEvent) shown() shown {
	return messageEventShown("BouncedEvent", event.EventInfo, event.MessageInfo,
		fieldOf("Details", event.Details.shown().set() != nil))
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (details BouncedDetails) Format(state fmt.State, verb rune) {
	details.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (details BouncedDetails) LogValue() slog.Value {
	return details.shown().logValue()
}

func (details BouncedDetails) shown() shown {
	return shown{typeName: "BouncedDetails", fields: []field{
		fieldOf("Code", details.Code != nil),
		fieldOf("Response", details.Response != nil),
		fieldOf("Classification", details.Classification != nil),
		fieldOf("Hard", details.Hard),
		fieldOf("Expired", details.Expired),
	}}
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event DeferredEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event DeferredEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*DeferredEvent) event() {}

func (*DeferredEvent) messageEvent() {}

func (event DeferredEvent) shown() shown {
	return messageEventShown("DeferredEvent", event.EventInfo, event.MessageInfo,
		fieldOf("Details", event.Details.shown().set() != nil))
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (details DeferredDetails) Format(state fmt.State, verb rune) {
	details.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (details DeferredDetails) LogValue() slog.Value {
	return details.shown().logValue()
}

func (details DeferredDetails) shown() shown {
	return shown{typeName: "DeferredDetails", fields: []field{
		fieldOf("Code", details.Code != nil),
		fieldOf("Response", details.Response != nil),
	}}
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event SpamComplaintEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event SpamComplaintEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*SpamComplaintEvent) event() {}

func (*SpamComplaintEvent) messageEvent() {}

func (event SpamComplaintEvent) shown() shown {
	return messageEventShown("SpamComplaintEvent", event.EventInfo, event.MessageInfo,
		fieldOf("Details", event.Details.shown().set() != nil))
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (details SpamComplaintDetails) Format(state fmt.State, verb rune) {
	details.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (details SpamComplaintDetails) LogValue() slog.Value {
	return details.shown().logValue()
}

func (details SpamComplaintDetails) shown() shown {
	return shown{typeName: "SpamComplaintDetails", fields: []field{
		fieldOf("FeedbackType", details.FeedbackType != nil),
	}}
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event UnsubscribedEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event UnsubscribedEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*UnsubscribedEvent) event() {}

func (*UnsubscribedEvent) messageEvent() {}

func (event UnsubscribedEvent) shown() shown {
	return messageEventShown("UnsubscribedEvent", event.EventInfo, event.MessageInfo,
		fieldOf("Details", event.Details.shown().set() != nil))
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (details UnsubscribedDetails) Format(state fmt.State, verb rune) {
	details.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (details UnsubscribedDetails) LogValue() slog.Value {
	return details.shown().logValue()
}

func (details UnsubscribedDetails) shown() shown {
	return shown{typeName: "UnsubscribedDetails", fields: []field{fieldOf("Source", details.Source != "")}}
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event OpenedEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event OpenedEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*OpenedEvent) event() {}

func (*OpenedEvent) messageEvent() {}

func (event OpenedEvent) shown() shown {
	return messageEventShown("OpenedEvent", event.EventInfo, event.MessageInfo,
		fieldOf("Details", event.Details.shown().set() != nil))
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (details OpenedDetails) Format(state fmt.State, verb rune) {
	details.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (details OpenedDetails) LogValue() slog.Value {
	return details.shown().logValue()
}

func (details OpenedDetails) shown() shown {
	return shown{typeName: "OpenedDetails", fields: []field{
		fieldOf("Automated", details.Automated != ""),
		fieldOf("Agent", details.Agent != nil),
		fieldOf("Reasons", details.Reasons != nil),
		fieldOf("Client", details.Client != nil),
		fieldOf("Device", details.Device != nil),
		fieldOf("First", details.First),
		fieldOf("FirstHuman", details.FirstHuman),
	}}
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event ClickedEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event ClickedEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*ClickedEvent) event() {}

func (*ClickedEvent) messageEvent() {}

func (event ClickedEvent) shown() shown {
	return messageEventShown("ClickedEvent", event.EventInfo, event.MessageInfo,
		fieldOf("Details", event.Details.shown().set() != nil))
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (details ClickedDetails) Format(state fmt.State, verb rune) {
	details.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (details ClickedDetails) LogValue() slog.Value {
	return details.shown().logValue()
}

func (details ClickedDetails) shown() shown {
	return shown{typeName: "ClickedDetails", fields: []field{
		fieldOf("Automated", details.Automated != ""),
		fieldOf("Agent", details.Agent != nil),
		fieldOf("Reasons", details.Reasons != nil),
		fieldOf("Client", details.Client != nil),
		fieldOf("Device", details.Device != nil),
		fieldOf("First", details.First),
		fieldOf("FirstHuman", details.FirstHuman),
		fieldOf("Link", details.Link != TrackedLink{}),
	}}
}

// Format prints the type, the ids of the delivery, the message, its server,
// its stream and its broadcast, and the names of the other fields set,
// never their values, under every verb.
func (event TrackingOptedOutEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event TrackingOptedOutEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*TrackingOptedOutEvent) event() {}

func (*TrackingOptedOutEvent) messageEvent() {}

func (event TrackingOptedOutEvent) shown() shown {
	return messageEventShown("TrackingOptedOutEvent", event.EventInfo, event.MessageInfo)
}
