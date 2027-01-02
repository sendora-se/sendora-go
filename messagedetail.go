package sendora

import (
	"fmt"
	"log/slog"
	"time"
)

// MessageDetail is one message as the log holds it: its recipients and
// where each stands, its attachments described, and its timeline, oldest
// event first.
type MessageDetail struct {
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
	// Suppressed holds each recipient that the message left out, as on
	// [Message].
	Suppressed []SuppressedMessageRecipient `json:"suppressed"`
	// Tracking says whether opens and clicks are recorded now, and why
	// tracking may have stayed out of a copy.
	Tracking MessageTracking `json:"tracking"`
	// Attachments describes the message's files. Their content is never
	// returned.
	Attachments []MessageAttachment `json:"attachments"`
	// Events is the message's timeline, oldest event first. It may hold
	// fewer opens and clicks than its recipients count.
	Events []TimelineEvent `json:"events"`
}

// MessageTracking says whether opens and clicks of a message are recorded
// now, and why tracking may have stayed out of a copy.
type MessageTracking struct {
	// RecordingOpens reports whether new opens of the message are recorded
	// now: by its own setting, then its broadcast's, then its stream's.
	RecordingOpens bool `json:"recordingOpens"`
	// RecordingClicks reports whether new clicks on the message's links are
	// recorded now, by the same settings as its opens.
	RecordingClicks bool `json:"recordingClicks"`
	// Skipped says why tracking stayed out of at least one copy, or is nil
	// when it stayed out of none.
	Skipped *TrackingSkipped `json:"skipped"`
}

// MessageAttachment describes a file of a message. Its content is never
// returned.
type MessageAttachment struct {
	// Name is the file's name, as the recipient saw it.
	Name string `json:"name"`
	// ContentType is the content's media type.
	ContentType string `json:"contentType"`
	// ContentID is the id that the file was sent with, which the HTML names
	// after cid: to show it, or nil for none.
	ContentID *string `json:"contentId"`
	// Size is the file's size in bytes, before encoding.
	Size int64 `json:"size"`
}

// TimelineEvent is one event on a message's timeline: what Sendora's mail
// server or the receiver said, or what tracking recorded.
type TimelineEvent struct {
	// Recipient is the recipient that the event is about, or nil for an
	// event about the whole message.
	Recipient *string `json:"recipient"`
	// Type says what the event records.
	Type TimelineEventType `json:"type"`
	// At is when it happened, in UTC.
	At time.Time `json:"at"`
	// Code is the SMTP status code that came with Details: the receiver's,
	// or that of Sendora's mail server where it wrote the text. It is nil
	// when there was none.
	Code *int64 `json:"code"`
	// Details is the receiver's reply. When it gave none, as when its server
	// did not answer, Sendora or its mail server wrote the text. For
	// TimelineEventTypeFeedback, it is the kind of report: abuse and fraud
	// are spam complaints, and auth-failure, not-spam, virus and other are
	// not. It is nil when there is no text.
	Details *string `json:"details"`
	// Classification is how a bounce was classified, such as
	// InvalidRecipient, or SendoraFailure when the message never left
	// Sendora. It is nil when Sendora cannot tell.
	Classification *string `json:"classification"`
	// Tracking is what tracking knows of an open or a click, or nil for any
	// other event.
	Tracking *TimelineEventTracking `json:"tracking"`
}

// TimelineEventTracking is what tracking knows of an open or a click on a
// message's timeline. Each label is a judgement, not a fact.
type TimelineEventTracking struct {
	// Automated says whether a machine rather than a person did it.
	Automated TrackingAutomated `json:"automated"`
	// Agent is the proxy or machine that it came through, or nil where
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
	// First reports whether it is the recipient's first event of its kind.
	First bool `json:"first"`
	// FirstHuman reports whether it is the recipient's first event of its
	// kind that was likely a person's.
	FirstHuman bool `json:"firstHuman"`
	// Link is the link that a click followed, or nil for an open.
	Link *TrackedLink `json:"link"`
}

// TrackedLink is a link of a message's HTML that a click followed.
type TrackedLink struct {
	// Index is the link's place in the HTML, the same in every copy, from 0.
	Index int64 `json:"index"`
	// URL is where the link led, or nil once it has gone with the message's
	// text and HTML.
	URL *string `json:"url"`
}

// Format prints the type, the message's ids and the names of the other
// fields set, never their values, under every verb.
func (detail MessageDetail) Format(state fmt.State, verb rune) {
	detail.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (detail MessageDetail) LogValue() slog.Value {
	return detail.shown().logValue()
}

func (detail MessageDetail) shown() shown {
	return shown{
		typeName: "MessageDetail",
		named: ids(valueOf("MessageID", detail.MessageID), valueOf("StreamID", detail.StreamID),
			valueOf("BroadcastID", held(detail.BroadcastID))),
		fields: []field{
			fieldOf("Status", detail.Status != ""),
			fieldOf("From", detail.From != ""),
			fieldOf("Subject", detail.Subject != ""),
			fieldOf("Tag", detail.Tag != nil),
			fieldOf("Metadata", detail.Metadata != nil),
			fieldOf("SubmittedAt", !detail.SubmittedAt.IsZero()),
			fieldOf("Test", detail.Test),
			fieldOf("Recipients", detail.Recipients != nil),
			fieldOf("Suppressed", detail.Suppressed != nil),
			fieldOf("Tracking", detail.Tracking != MessageTracking{}),
			fieldOf("Attachments", detail.Attachments != nil),
			fieldOf("Events", detail.Events != nil),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (tracking MessageTracking) Format(state fmt.State, verb rune) {
	tracking.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (tracking MessageTracking) LogValue() slog.Value {
	return tracking.shown().logValue()
}

func (tracking MessageTracking) shown() shown {
	return shown{typeName: "MessageTracking", fields: []field{
		fieldOf("RecordingOpens", tracking.RecordingOpens),
		fieldOf("RecordingClicks", tracking.RecordingClicks),
		fieldOf("Skipped", tracking.Skipped != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (attachment MessageAttachment) Format(state fmt.State, verb rune) {
	attachment.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (attachment MessageAttachment) LogValue() slog.Value {
	return attachment.shown().logValue()
}

func (attachment MessageAttachment) shown() shown {
	return shown{typeName: "MessageAttachment", fields: []field{
		fieldOf("Name", attachment.Name != ""),
		fieldOf("ContentType", attachment.ContentType != ""),
		fieldOf("ContentID", attachment.ContentID != nil),
		fieldOf("Size", attachment.Size != 0),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (event TimelineEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event TimelineEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (event TimelineEvent) shown() shown {
	return shown{typeName: "TimelineEvent", fields: []field{
		fieldOf("Recipient", event.Recipient != nil),
		fieldOf("Type", event.Type != ""),
		fieldOf("At", !event.At.IsZero()),
		fieldOf("Code", event.Code != nil),
		fieldOf("Details", event.Details != nil),
		fieldOf("Classification", event.Classification != nil),
		fieldOf("Tracking", event.Tracking != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (tracking TimelineEventTracking) Format(state fmt.State, verb rune) {
	tracking.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (tracking TimelineEventTracking) LogValue() slog.Value {
	return tracking.shown().logValue()
}

func (tracking TimelineEventTracking) shown() shown {
	return shown{typeName: "TimelineEventTracking", fields: []field{
		fieldOf("Automated", tracking.Automated != ""),
		fieldOf("Agent", tracking.Agent != nil),
		fieldOf("Reasons", tracking.Reasons != nil),
		fieldOf("Client", tracking.Client != nil),
		fieldOf("Device", tracking.Device != nil),
		fieldOf("First", tracking.First),
		fieldOf("FirstHuman", tracking.FirstHuman),
		fieldOf("Link", tracking.Link != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (link TrackedLink) Format(state fmt.State, verb rune) {
	link.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (link TrackedLink) LogValue() slog.Value {
	return link.shown().logValue()
}

func (link TrackedLink) shown() shown {
	return shown{typeName: "TrackedLink", fields: []field{
		fieldOf("Index", link.Index != 0),
		fieldOf("URL", link.URL != nil),
	}}
}
