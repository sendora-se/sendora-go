package sendora

import (
	"fmt"
	"log/slog"
	"slices"
	"time"
)

// InboundEvent is the inbound event: an inbound stream received a message.
// It always carries the message's reference, which [InboundResource.Get]
// reads whole, and carries the message itself in Content for a webhook
// whose InboundContent is [InboundContentFull].
type InboundEvent struct {
	EventInfo

	// InboundMessageID is the received message's id, which the calls of
	// [InboundResource] take.
	InboundMessageID string `json:"inboundMessageId"`
	// ServerID is the server whose stream received the message.
	ServerID string `json:"serverId"`
	// StreamID is the inbound stream that received the message.
	StreamID string `json:"streamId"`
	// ReceivedAt is when Sendora accepted the message from the sending
	// server, in UTC.
	ReceivedAt time.Time `json:"receivedAt"`
	// EnvelopeRecipient is the address of the server's that the message was
	// sent to.
	EnvelopeRecipient string `json:"envelopeRecipient"`
	// MailboxHash is the text after the plus sign in that address, or nil
	// when it had none.
	MailboxHash *string `json:"mailboxHash"`
	// SizeBytes is the message's size as it was received, in bytes.
	SizeBytes int64 `json:"sizeBytes"`
	// AttachmentCount is how many attachments the message has.
	AttachmentCount int64 `json:"attachmentCount"`
	// HasText reports whether the message has a plain-text body.
	HasText bool `json:"hasText"`
	// HasHTML reports whether the message has an HTML body.
	HasHTML bool `json:"hasHtml"`
	// Authentication holds what Sendora found when it checked the message's
	// SPF, DKIM, DMARC and ARC.
	Authentication InboundAuthentication `json:"authentication"`
	// ParseIssue names what the parser met, such as truncated_multipart, or
	// is nil when the message parsed clean.
	ParseIssue *string `json:"parseIssue"`
	// Content is the message itself, which Sendora sends beside the
	// reference, or nil for a webhook whose InboundContent is
	// [InboundContentReference].
	Content *InboundEventContent `json:",embed"`
}

// InboundEventContent is a received message itself, as an [InboundEvent]
// carries it. Once ContentOmitted is [ContentOmittedExpired], every other
// field is nil or empty.
type InboundEventContent struct {
	// Envelope is what the sending server gave in SMTP, or nil once the
	// content is gone.
	Envelope *InboundEnvelope `json:"envelope"`
	// From is the From header's address, or nil without one. It may be
	// forged unless the event's Authentication.DMARC is [AuthVerdictPass].
	From *InboundAddress `json:"from"`
	// ReplyTo holds the Reply-To header's addresses.
	ReplyTo []InboundAddress `json:"replyTo"`
	// To holds the first 100 of the To header's addresses.
	To []InboundAddress `json:"to"`
	// ToCount is how many addresses the To header held.
	ToCount int64 `json:"toCount"`
	// Cc holds the first 100 of the Cc header's addresses.
	Cc []InboundAddress `json:"cc"`
	// CcCount is how many addresses the Cc header held.
	CcCount int64 `json:"ccCount"`
	// Subject is the subject line, or nil without one.
	Subject *string `json:"subject"`
	// Date is the sender's Date header, in UTC, or nil when it named no real
	// moment.
	Date *time.Time `json:"date"`
	// MessageIDHeader is the Message-ID header, or nil without one.
	MessageIDHeader *string `json:"messageIdHeader"`
	// InReplyTo is the In-Reply-To header, or nil without one.
	InReplyTo *string `json:"inReplyTo"`
	// References holds the message ids of the References header, in its
	// order.
	References []string `json:"references"`
	// Headers holds every header, in the order that they came.
	Headers []InboundHeader `json:"headers"`
	// Text is the plain-text body, or nil without one or when it was over
	// 1 MiB, as ContentOmitted then says.
	Text *string `json:"text"`
	// HTML is the HTML body as it was received, or nil without one or when
	// it was over 2 MiB, as ContentOmitted then says.
	HTML *string `json:"html"`
	// Attachments describes each attachment, whose bytes
	// [InboundResource.Attachment] returns.
	Attachments []InboundAttachment `json:"attachments"`
	// ContentOmitted says what the event left out, or is nil when it left
	// out nothing.
	ContentOmitted *ContentOmitted `json:"contentOmitted"`
}

// InboundAttachment describes an attachment of a received message, as an
// [InboundEvent] carries it.
type InboundAttachment struct {
	// Position is the attachment's place among the message's attachments,
	// from 0.
	Position int64 `json:"position"`
	// Name is the file's name without any folder before it.
	Name string `json:"name"`
	// ContentType is the type that the sender declared, such as
	// application/pdf.
	ContentType string `json:"contentType"`
	// ContentID is the id that the HTML's cid: reference names, or nil for
	// none.
	ContentID *string `json:"contentId"`
	// Size is the attachment's size in bytes.
	Size int64 `json:"size"`
	// Inline reports whether the attachment is shown in the body rather than
	// offered as a file.
	Inline bool `json:"inline"`
}

// Format prints the type, the ids of the delivery, the message, its server
// and its stream, and the names of the other fields set, never their
// values, under every verb.
func (event InboundEvent) Format(state fmt.State, verb rune) {
	event.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (event InboundEvent) LogValue() slog.Value {
	return event.shown().logValue()
}

func (*InboundEvent) event() {}

func (event InboundEvent) shown() shown {
	named := slices.Concat(event.shownIDs(), ids(valueOf("InboundMessageID", event.InboundMessageID),
		valueOf("ServerID", event.ServerID), valueOf("StreamID", event.StreamID)))

	return shown{typeName: "InboundEvent", named: named, fields: append(event.shownFields(),
		fieldOf("ReceivedAt", !event.ReceivedAt.IsZero()),
		fieldOf("EnvelopeRecipient", event.EnvelopeRecipient != ""),
		fieldOf("MailboxHash", event.MailboxHash != nil),
		fieldOf("SizeBytes", event.SizeBytes != 0),
		fieldOf("AttachmentCount", event.AttachmentCount != 0),
		fieldOf("HasText", event.HasText),
		fieldOf("HasHTML", event.HasHTML),
		fieldOf("Authentication", event.Authentication != InboundAuthentication{}),
		fieldOf("ParseIssue", event.ParseIssue != nil),
		fieldOf("Content", event.Content != nil),
	)}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (content InboundEventContent) Format(state fmt.State, verb rune) {
	content.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (content InboundEventContent) LogValue() slog.Value {
	return content.shown().logValue()
}

func (content InboundEventContent) shown() shown {
	return shown{typeName: "InboundEventContent", fields: []field{
		fieldOf("Envelope", content.Envelope != nil),
		fieldOf("From", content.From != nil),
		fieldOf("ReplyTo", content.ReplyTo != nil),
		fieldOf("To", content.To != nil),
		fieldOf("ToCount", content.ToCount != 0),
		fieldOf("Cc", content.Cc != nil),
		fieldOf("CcCount", content.CcCount != 0),
		fieldOf("Subject", content.Subject != nil),
		fieldOf("Date", content.Date != nil),
		fieldOf("MessageIDHeader", content.MessageIDHeader != nil),
		fieldOf("InReplyTo", content.InReplyTo != nil),
		fieldOf("References", content.References != nil),
		fieldOf("Headers", content.Headers != nil),
		fieldOf("Text", content.Text != nil),
		fieldOf("HTML", content.HTML != nil),
		fieldOf("Attachments", content.Attachments != nil),
		fieldOf("ContentOmitted", content.ContentOmitted != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (attachment InboundAttachment) Format(state fmt.State, verb rune) {
	attachment.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (attachment InboundAttachment) LogValue() slog.Value {
	return attachment.shown().logValue()
}

func (attachment InboundAttachment) shown() shown {
	return shown{typeName: "InboundAttachment", fields: []field{
		fieldOf("Position", attachment.Position != 0),
		fieldOf("Name", attachment.Name != ""),
		fieldOf("ContentType", attachment.ContentType != ""),
		fieldOf("ContentID", attachment.ContentID != nil),
		fieldOf("Size", attachment.Size != 0),
		fieldOf("Inline", attachment.Inline),
	}}
}
