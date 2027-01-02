package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// EmailResource sends messages, one at a time or up to 100 at once. Every
// send goes under an idempotency key, the caller's or a new one, so that a
// retry never sends a message twice.
type EmailResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// Email is one message to send, as [EmailResource.Send] takes it and as each
// message of a batch is. A field left at its zero value is not sent.
//
// The API needs Text, HTML or both, and refuses a message with neither. The
// SDK checks no value that the API checks, since the API names each field
// that is wrong.
type Email struct {
	// From is the sender, whose domain must be a verified sending domain of
	// the account, and one that the server may send from. A test server may
	// also send from any address at simulator.sendora.se.
	From Address `json:"from"`
	// StreamID is the stream of the server that the message goes on. Left
	// empty, it is the server's default transactional stream.
	StreamID string `json:"streamId,omitzero"`
	// To holds the recipients. At most 50 fit across To, Cc and Bcc.
	To []Address `json:"to"`
	// Cc holds the recipients whom every recipient sees.
	Cc []Address `json:"cc,omitzero"`
	// Bcc holds the recipients hidden from the others.
	Bcc []Address `json:"bcc,omitzero"`
	// Subject is the subject line, from 1 to 998 characters.
	Subject string `json:"subject"`
	// Text is the plain-text part.
	Text string `json:"text,omitzero"`
	// HTML is the HTML part.
	HTML string `json:"html,omitzero"`
	// Headers holds custom headers by name. The API refuses a header that
	// Sendora sets itself, such as From or DKIM-Signature.
	Headers map[string]string `json:"headers,omitzero"`
	// Attachments holds the files that go with the message. At most 20 fit,
	// and the message may not pass 10 MB.
	Attachments []Attachment `json:"attachments,omitzero"`
	// Tag is a label of up to 100 characters, which the message and its
	// events return.
	Tag string `json:"tag,omitzero"`
	// Metadata holds up to 20 pairs of the program's own, which the message
	// and its events return.
	Metadata map[string]string `json:"metadata,omitzero"`
	// TrackOpens sets whether the message's opens are tracked, whatever its
	// stream's setting says, and nil lets the stream decide. True fails with
	// [ErrorCodeTrackingNotConfirmed] until an administrator has switched
	// tracking on in the dashboard.
	TrackOpens *bool `json:"trackOpens,omitzero"`
	// TrackLinks sets whether the message's links are tracked, as TrackOpens
	// sets its opens.
	TrackLinks *bool `json:"trackLinks,omitzero"`
}

// AcceptedEmail is what [EmailResource.Send] returns once the API has
// accepted a message. Delivery, deferral, bounce and complaint come later,
// as events on the message and as webhooks.
type AcceptedEmail struct {
	// MessageID is the message's id, which the message log, its events and
	// the webhooks name.
	MessageID string `json:"messageId"`
	// Status is where the message stands.
	Status AcceptedEmailStatus `json:"status"`
	// SubmittedAt is when the API accepted the message, in UTC.
	SubmittedAt time.Time `json:"submittedAt"`
	// Test reports whether the message went to a test server, which
	// delivers nothing.
	Test bool `json:"test"`
	// Suppressed holds the recipients that the message leaves out, since
	// they are on the suppression list of its stream. No event or webhook
	// tells of them. It is empty when the message goes to everybody.
	Suppressed SuppressedRecipients `json:"suppressed"`
}

// Send sends one message, and returns once the API has accepted it. It goes
// under a new idempotency key, or under the caller's from
// [WithIdempotencyKey], which the error of a failed send returns, so that
// repeating the send under it sends nothing twice.
//
// The answer's Suppressed lists each recipient that the message left out,
// since the address is on a suppression list. When every recipient is, Send
// fails with [ErrorCodeRecipientSuppressed].
//
// Send fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of the message is not UTF-8.
func (resource EmailResource) Send(ctx context.Context, email Email, options ...CallOption) (*AcceptedEmail, error) {
	body, err := bodyOf(email)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Email.Send", method: http.MethodPost, route: "/v1/email", body: body,
		keyed: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[AcceptedEmail](ctx, resource.calls(), request)
}

// SendBatch sends up to 100 messages at once, and returns a result for each,
// in order. A message is accepted, or refused as a single send of it would
// have been, and the batch as a whole never fails halfway, so read each
// result. A batch goes under an idempotency key, as a send does, and a
// message accepted before comes back as replayed.
//
// SendBatch fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of a message is not UTF-8.
func (resource EmailResource) SendBatch(ctx context.Context, emails []Email, options ...CallOption,
) (*BatchResult, error) {
	body, err := bodyOf(emails)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Email.SendBatch", method: http.MethodPost, route: "/v1/email/batch",
		body: body, keyed: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[BatchResult](ctx, resource.calls(), request)
}

// Format prints the type alone under every verb.
func (resource EmailResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource EmailResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (EmailResource) shown() shown {
	return shown{typeName: "EmailResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (email Email) Format(state fmt.State, verb rune) {
	email.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (email Email) LogValue() slog.Value {
	return email.shown().logValue()
}

func (email Email) shown() shown {
	return shown{typeName: "Email", fields: []field{
		fieldOf("From", email.From != Address{}),
		fieldOf("StreamID", email.StreamID != ""),
		fieldOf("To", email.To != nil),
		fieldOf("Cc", email.Cc != nil),
		fieldOf("Bcc", email.Bcc != nil),
		fieldOf("Subject", email.Subject != ""),
		fieldOf("Text", email.Text != ""),
		fieldOf("HTML", email.HTML != ""),
		fieldOf("Headers", email.Headers != nil),
		fieldOf("Attachments", email.Attachments != nil),
		fieldOf("Tag", email.Tag != ""),
		fieldOf("Metadata", email.Metadata != nil),
		fieldOf("TrackOpens", email.TrackOpens != nil),
		fieldOf("TrackLinks", email.TrackLinks != nil),
	}}
}

// Format prints the type, the message's id and the names of the other
// fields set, never their values, under every verb.
func (accepted AcceptedEmail) Format(state fmt.State, verb rune) {
	accepted.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (accepted AcceptedEmail) LogValue() slog.Value {
	return accepted.shown().logValue()
}

func (accepted AcceptedEmail) shown() shown {
	return shown{typeName: "AcceptedEmail", named: ids(valueOf("MessageID", accepted.MessageID)), fields: []field{
		fieldOf("Status", accepted.Status != ""),
		fieldOf("SubmittedAt", !accepted.SubmittedAt.IsZero()),
		fieldOf("Test", accepted.Test),
		fieldOf("Suppressed", accepted.Suppressed != SuppressedRecipients{}),
	}}
}
