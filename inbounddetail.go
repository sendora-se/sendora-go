package sendora

import (
	"fmt"
	"log/slog"
	"time"
)

// InboundMessageDetail is one received message with everything but the
// bytes of its attachments, as [InboundResource.Get] returns it. Once the
// stream's content window has passed, ContentAvailable is false, and the
// content fields are nil or empty.
type InboundMessageDetail struct {
	// InboundMessageID is the message's id, which the other calls of
	// [InboundResource] take.
	InboundMessageID string `json:"inboundMessageId"`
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
	// ParseIssue names what the parser met, such as truncated_multipart, or
	// is nil when the message parsed clean. After a hard issue, such as
	// no_headers, the parsed parts are empty, and the raw message keeps what
	// came.
	ParseIssue *string `json:"parseIssue"`
	// Authentication holds what Sendora found when it checked the message's
	// SPF, DKIM, DMARC and ARC.
	Authentication InboundAuthentication `json:"authentication"`
	// ContentAvailable reports whether the message's content is still
	// stored. Once the stream's content window has passed, its reference
	// remains, and its content fields are nil or empty.
	ContentAvailable bool `json:"contentAvailable"`
	// ContentExpiresAt is when the message's content goes, in UTC.
	ContentExpiresAt time.Time `json:"contentExpiresAt"`
	// From is the From header's address, or nil without one or once the
	// content is gone.
	From *InboundAddress `json:"from"`
	// Subject is the subject line, or nil without one or once the content is
	// gone.
	Subject *string `json:"subject"`
	// Date is the sender's Date header, in UTC, or nil when it named no real
	// moment or once the content is gone.
	Date *time.Time `json:"date"`
	// Envelope is what the sending server gave in SMTP, or nil once the
	// content is gone.
	Envelope *InboundEnvelope `json:"envelope"`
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
	// MessageIDHeader is the Message-ID header, or nil without one.
	MessageIDHeader *string `json:"messageIdHeader"`
	// InReplyTo is the In-Reply-To header, or nil without one.
	InReplyTo *string `json:"inReplyTo"`
	// References holds the message ids of the References header, in its
	// order.
	References []string `json:"references"`
	// Headers holds every header, in the order that they came. It is nil
	// once the content is gone, as it is after a hard parse issue.
	Headers []InboundHeader `json:"headers"`
	// Text is the plain-text body, or nil without one or once the content is
	// gone.
	Text *string `json:"text"`
	// HTML is the HTML body as it was received, or nil without one or once
	// the content is gone.
	HTML *string `json:"html"`
	// Attachments describes each attachment, whose bytes
	// [InboundResource.Attachment] returns.
	Attachments []InboundMessageAttachment `json:"attachments"`
}

// InboundEnvelope is what the server that sent a message gave in SMTP.
type InboundEnvelope struct {
	// Sender is the address in MAIL FROM, or nil for a bounce, which has
	// none.
	Sender *string `json:"sender"`
}

// InboundHeader is one header of a received message, as it came.
type InboundHeader struct {
	// Name is the header's name, such as Subject.
	Name string `json:"name"`
	// Value is the header's value.
	Value string `json:"value"`
}

// InboundMessageAttachment describes an attachment of a received message,
// whose bytes [InboundResource.Attachment] returns.
type InboundMessageAttachment struct {
	// AttachmentID is the attachment's id, which [InboundResource.Attachment]
	// takes.
	AttachmentID string `json:"attachmentId"`
	// Position is the attachment's place among the message's attachments,
	// from 0.
	Position int64 `json:"position"`
	// Name is the file's name without any folder before it, or nil once the
	// content is gone.
	Name *string `json:"name"`
	// ContentType is the type that the sender declared, such as
	// application/pdf, or nil once the content is gone.
	ContentType *string `json:"contentType"`
	// ContentID is the id that the HTML's cid: reference names, or nil for
	// none or once the content is gone.
	ContentID *string `json:"contentId"`
	// Size is the attachment's size in bytes.
	Size int64 `json:"size"`
	// Inline reports whether the attachment is shown in the body rather than
	// offered as a file.
	Inline bool `json:"inline"`
}

// Format prints the type, the ids of the message and its stream and the
// names of the other fields set, never their values, under every verb.
func (detail InboundMessageDetail) Format(state fmt.State, verb rune) {
	detail.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (detail InboundMessageDetail) LogValue() slog.Value {
	return detail.shown().logValue()
}

func (detail InboundMessageDetail) shown() shown {
	return shown{
		typeName: "InboundMessageDetail",
		named:    ids(valueOf("InboundMessageID", detail.InboundMessageID), valueOf("StreamID", detail.StreamID)),
		fields: []field{
			fieldOf("ReceivedAt", !detail.ReceivedAt.IsZero()),
			fieldOf("EnvelopeRecipient", detail.EnvelopeRecipient != ""),
			fieldOf("MailboxHash", detail.MailboxHash != nil),
			fieldOf("SizeBytes", detail.SizeBytes != 0),
			fieldOf("AttachmentCount", detail.AttachmentCount != 0),
			fieldOf("HasText", detail.HasText),
			fieldOf("HasHTML", detail.HasHTML),
			fieldOf("ParseIssue", detail.ParseIssue != nil),
			fieldOf("Authentication", detail.Authentication != InboundAuthentication{}),
			fieldOf("ContentAvailable", detail.ContentAvailable),
			fieldOf("ContentExpiresAt", !detail.ContentExpiresAt.IsZero()),
			fieldOf("From", detail.From != nil),
			fieldOf("Subject", detail.Subject != nil),
			fieldOf("Date", detail.Date != nil),
			fieldOf("Envelope", detail.Envelope != nil),
			fieldOf("ReplyTo", detail.ReplyTo != nil),
			fieldOf("To", detail.To != nil),
			fieldOf("ToCount", detail.ToCount != 0),
			fieldOf("Cc", detail.Cc != nil),
			fieldOf("CcCount", detail.CcCount != 0),
			fieldOf("MessageIDHeader", detail.MessageIDHeader != nil),
			fieldOf("InReplyTo", detail.InReplyTo != nil),
			fieldOf("References", detail.References != nil),
			fieldOf("Headers", detail.Headers != nil),
			fieldOf("Text", detail.Text != nil),
			fieldOf("HTML", detail.HTML != nil),
			fieldOf("Attachments", detail.Attachments != nil),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (envelope InboundEnvelope) Format(state fmt.State, verb rune) {
	envelope.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (envelope InboundEnvelope) LogValue() slog.Value {
	return envelope.shown().logValue()
}

func (envelope InboundEnvelope) shown() shown {
	return shown{typeName: "InboundEnvelope", fields: []field{fieldOf("Sender", envelope.Sender != nil)}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (header InboundHeader) Format(state fmt.State, verb rune) {
	header.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (header InboundHeader) LogValue() slog.Value {
	return header.shown().logValue()
}

func (header InboundHeader) shown() shown {
	return shown{typeName: "InboundHeader", fields: []field{
		fieldOf("Name", header.Name != ""),
		fieldOf("Value", header.Value != ""),
	}}
}

// Format prints the type, the attachment's id and the names of the other
// fields set, never their values, under every verb.
func (attachment InboundMessageAttachment) Format(state fmt.State, verb rune) {
	attachment.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (attachment InboundMessageAttachment) LogValue() slog.Value {
	return attachment.shown().logValue()
}

func (attachment InboundMessageAttachment) shown() shown {
	return shown{
		typeName: "InboundMessageAttachment",
		named:    ids(valueOf("AttachmentID", attachment.AttachmentID)),
		fields: []field{
			fieldOf("Position", attachment.Position != 0),
			fieldOf("Name", attachment.Name != nil),
			fieldOf("ContentType", attachment.ContentType != nil),
			fieldOf("ContentID", attachment.ContentID != nil),
			fieldOf("Size", attachment.Size != 0),
			fieldOf("Inline", attachment.Inline),
		},
	}
}
