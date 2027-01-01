package sendora

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"time"
)

// InboundResource searches and reads the mail that the key's server
// received on its inbound stream, and downloads a message as it came and its
// attachments. A message's content stays for its stream's
// ContentRetentionDays, and its reference after that.
type InboundResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// InboundSearch is the filters of a search of the received mail, as
// [InboundResource.Search] takes them. Every filter is optional, and a
// search with none lists every received message, newest first.
type InboundSearch struct {
	// StreamID finds the messages received on a stream of the server.
	StreamID string `json:"streamId,omitzero"`
	// From finds the messages from an address, in the envelope or in the
	// From header, and those that name it in another header, such as Sender
	// or Cc.
	From string `json:"from,omitzero"`
	// Recipient finds the messages sent to an address of the server's, the
	// envelope recipient.
	Recipient string `json:"recipient,omitzero"`
	// MailboxHash finds the messages whose address carried this text after
	// its plus sign, such as ticket-42 in support+ticket-42@example.se. Nil
	// leaves the filter out. An address with nothing after its plus sign has
	// no mailbox hash, so "" finds no message.
	MailboxHash *string `json:"mailboxHash,omitzero"`
	// ReceivedFrom finds the messages that Sendora accepted at this time or
	// later.
	ReceivedFrom time.Time `json:"receivedFrom,omitzero"`
	// ReceivedTo finds the messages that Sendora accepted before this time.
	ReceivedTo time.Time `json:"receivedTo,omitzero"`
	// Limit sets how many messages a page holds, from 1 to 100, and 50 when
	// it is 0.
	Limit int64 `json:"limit,omitzero"`
	// After starts after a page, from the page's Next.
	After string `json:"after,omitzero"`
}

// InboundPage is one page of a search of the received mail.
type InboundPage struct {
	// Messages holds the page's messages, newest first.
	Messages []InboundMessage `json:"messages"`
	// Next is what the next page's search takes as After, or nil on the last
	// page.
	Next *string `json:"next"`
}

// InboundMessage is one received message of a search, with its sizes and
// verdicts. [InboundMessageDetail] holds its content too.
type InboundMessage struct {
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
	// remains, and its content fields are nil.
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
}

// InboundAuthentication is what Sendora found when it checked a received
// message. Each verdict is unchecked until the checks have run.
type InboundAuthentication struct {
	// SPF is SPF's verdict on the address in MAIL FROM.
	SPF SPFVerdict `json:"spf"`
	// SPFHelo is SPF's verdict on the name that the sending server gave in
	// HELO.
	SPFHelo SPFVerdict `json:"spfHelo"`
	// DKIM is DKIM's verdict, a pass when any signature verifies.
	DKIM AuthVerdict `json:"dkim"`
	// DMARC is DMARC's verdict on the domain of the From header.
	DMARC AuthVerdict `json:"dmarc"`
	// DMARCPolicy is what that domain asks a receiver to do with mail that
	// fails DMARC, or nil unless DMARC failed.
	DMARCPolicy *DMARCPolicy `json:"dmarcPolicy"`
	// ARC is ARC's verdict on the seals of the servers that forwarded the
	// message.
	ARC ARCVerdict `json:"arc"`
	// CheckedAt is when the checks ran, in UTC, or nil until they have.
	CheckedAt *time.Time `json:"checkedAt"`
}

// InboundAddress is an address of a received message's header, such as
// From or To, and the name beside it.
type InboundAddress struct {
	// Address is the address.
	Address string `json:"address"`
	// Name is the name beside the address, or nil for none.
	Name *string `json:"name"`
}

// Search returns one page of the received messages that the search matches,
// newest first. Pass the page's Next as the next search's After, or range
// over [InboundResource.SearchAll] instead. A StreamID that names no stream
// of the server fails with [ErrorCodeStreamNotFound], and a malformed
// filter, such as a From that is no address, with [ErrorCodeInvalidRequest].
//
// Search fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of the search is not UTF-8.
func (resource InboundResource) Search(ctx context.Context, search InboundSearch, options ...CallOption,
) (*InboundPage, error) {
	return inboundPage(ctx, resource.calls(), "Inbound.Search", search, options)
}

// SearchAll returns every received message that the search matches, newest
// first, starting after the search's After. It fetches a page only when the
// loop reaches it, and none after a break. A page that fails yields its
// error once, with no message, and ends the loop, as does a search that
// fails before any request.
func (resource InboundResource) SearchAll(ctx context.Context, search InboundSearch, options ...CallOption,
) iter.Seq2[*InboundMessage, error] {
	// Each page sends the mailbox hash that the search held when it started.
	if search.MailboxHash != nil {
		search.MailboxHash = new(*search.MailboxHash)
	}

	calls := resource.calls()

	return pages(search.After, func(after string) (*InboundPage, error) {
		page := search
		page.After = after

		return inboundPage(ctx, calls, "Inbound.SearchAll", page, options)
	}, func(page *InboundPage) ([]InboundMessage, *string) {
		return page.Messages, page.Next
	})
}

// Get returns one received message with everything but the bytes of its
// attachments: its envelope, its parties, its headers, its text and HTML,
// and its attachments described. Once the stream's content window has
// passed, ContentAvailable is false and the content fields are nil.
//
// An id that is no received message of the server fails with
// [ErrorCodeNotFound], and content that cannot be opened with
// [ErrorCodeContentUnreadable]. Get fails with an error that wraps
// [ErrInvalidArgument], before any request, when inboundMessageID is empty,
// ., .. or domains, or not UTF-8.
func (resource InboundResource) Get(ctx context.Context, inboundMessageID string, options ...CallOption,
) (*InboundMessageDetail, error) {
	escaped, err := messageSegment(inboundMessageID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Inbound.Get", method: http.MethodGet, route: "/v1/inbound/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[InboundMessageDetail](ctx, resource.calls(), request)
}

// Raw returns the message byte for byte as it was received, in the form of
// message/rfc822, as an .eml file holds it. The whole message comes at once,
// up to the 35 MiB that a received message may be, so give a large one a
// longer [WithAttemptTimeout] through [Client.With].
//
// Once the stream's content window has passed, Raw fails with
// [ErrorCodeContentExpired], and content that cannot be opened with
// [ErrorCodeContentUnreadable]. An id that is no received message of the
// server fails with [ErrorCodeNotFound]. Raw fails with an error that wraps
// [ErrInvalidArgument], before any request, when inboundMessageID is empty,
// ., .. or domains, or not UTF-8.
func (resource InboundResource) Raw(ctx context.Context, inboundMessageID string, options ...CallOption,
) ([]byte, error) {
	escaped, err := messageSegment(inboundMessageID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Inbound.Raw", method: http.MethodGet, route: "/v1/inbound/{id}/raw",
		ids: []string{escaped}, idempotent: true, download: true}.under(options)
	if err != nil {
		return nil, err
	}

	return bytesOf(ctx, resource.calls(), request)
}

// Attachment returns the bytes of a received message's attachment, whatever
// type the sender declared. The message's Attachments give each one's id,
// name and declared type, and an attachment may be empty.
//
// Once the stream's content window has passed, Attachment fails with
// [ErrorCodeContentExpired], and content that cannot be opened with
// [ErrorCodeContentUnreadable]. An id that is no received message of the
// server, or no attachment of the message, fails with [ErrorCodeNotFound].
// Attachment fails with an error that wraps [ErrInvalidArgument], before any
// request, when inboundMessageID or attachmentID is empty, . or .., or not
// UTF-8, or inboundMessageID is domains.
func (resource InboundResource) Attachment(ctx context.Context, inboundMessageID, attachmentID string,
	options ...CallOption,
) ([]byte, error) {
	message, err := messageSegment(inboundMessageID)
	if err != nil {
		return nil, err
	}

	attachment, err := segment("attachmentID", attachmentID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Inbound.Attachment", method: http.MethodGet,
		route: "/v1/inbound/{id}/attachments/{attachmentId}", ids: []string{message, attachment}, idempotent: true,
		download: true}.under(options)
	if err != nil {
		return nil, err
	}

	return bytesOf(ctx, resource.calls(), request)
}

// Format prints the type alone under every verb.
func (resource InboundResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource InboundResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (InboundResource) shown() shown {
	return shown{typeName: "InboundResource"}
}

// The API keeps the server's inbound domains at /v1/inbound/domains.
func messageSegment(inboundMessageID string) (string, error) {
	if inboundMessageID == "domains" {
		return "", fmt.Errorf("%w: inboundMessageID is domains, which would send the call to another route",
			ErrInvalidArgument)
	}

	return segment("inboundMessageID", inboundMessageID)
}

func inboundPage(ctx context.Context, calls caller, operation string, search InboundSearch, options []CallOption,
) (*InboundPage, error) {
	body, err := bodyOf(search)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: operation, method: http.MethodPost, route: "/v1/inbound/search", body: body,
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[InboundPage](ctx, calls, request)
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (search InboundSearch) Format(state fmt.State, verb rune) {
	search.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (search InboundSearch) LogValue() slog.Value {
	return search.shown().logValue()
}

func (search InboundSearch) shown() shown {
	return shown{typeName: "InboundSearch", fields: []field{
		fieldOf("StreamID", search.StreamID != ""),
		fieldOf("From", search.From != ""),
		fieldOf("Recipient", search.Recipient != ""),
		fieldOf("MailboxHash", search.MailboxHash != nil),
		fieldOf("ReceivedFrom", !search.ReceivedFrom.IsZero()),
		fieldOf("ReceivedTo", !search.ReceivedTo.IsZero()),
		fieldOf("Limit", search.Limit != 0),
		fieldOf("After", search.After != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (page InboundPage) Format(state fmt.State, verb rune) {
	page.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (page InboundPage) LogValue() slog.Value {
	return page.shown().logValue()
}

func (page InboundPage) shown() shown {
	return shown{typeName: "InboundPage", fields: []field{
		fieldOf("Messages", page.Messages != nil),
		fieldOf("Next", page.Next != nil),
	}}
}

// Format prints the type, the ids of the message and its stream and the
// names of the other fields set, never their values, under every verb.
func (message InboundMessage) Format(state fmt.State, verb rune) {
	message.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (message InboundMessage) LogValue() slog.Value {
	return message.shown().logValue()
}

func (message InboundMessage) shown() shown {
	return shown{
		typeName: "InboundMessage",
		named:    ids(valueOf("InboundMessageID", message.InboundMessageID), valueOf("StreamID", message.StreamID)),
		fields: []field{
			fieldOf("ReceivedAt", !message.ReceivedAt.IsZero()),
			fieldOf("EnvelopeRecipient", message.EnvelopeRecipient != ""),
			fieldOf("MailboxHash", message.MailboxHash != nil),
			fieldOf("SizeBytes", message.SizeBytes != 0),
			fieldOf("AttachmentCount", message.AttachmentCount != 0),
			fieldOf("HasText", message.HasText),
			fieldOf("HasHTML", message.HasHTML),
			fieldOf("ParseIssue", message.ParseIssue != nil),
			fieldOf("Authentication", message.Authentication != InboundAuthentication{}),
			fieldOf("ContentAvailable", message.ContentAvailable),
			fieldOf("ContentExpiresAt", !message.ContentExpiresAt.IsZero()),
			fieldOf("From", message.From != nil),
			fieldOf("Subject", message.Subject != nil),
			fieldOf("Date", message.Date != nil),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (authentication InboundAuthentication) Format(state fmt.State, verb rune) {
	authentication.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (authentication InboundAuthentication) LogValue() slog.Value {
	return authentication.shown().logValue()
}

func (authentication InboundAuthentication) shown() shown {
	return shown{typeName: "InboundAuthentication", fields: []field{
		fieldOf("SPF", authentication.SPF != ""),
		fieldOf("SPFHelo", authentication.SPFHelo != ""),
		fieldOf("DKIM", authentication.DKIM != ""),
		fieldOf("DMARC", authentication.DMARC != ""),
		fieldOf("DMARCPolicy", authentication.DMARCPolicy != nil),
		fieldOf("ARC", authentication.ARC != ""),
		fieldOf("CheckedAt", authentication.CheckedAt != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (address InboundAddress) Format(state fmt.State, verb rune) {
	address.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (address InboundAddress) LogValue() slog.Value {
	return address.shown().logValue()
}

func (address InboundAddress) shown() shown {
	return shown{typeName: "InboundAddress", fields: []field{
		fieldOf("Address", address.Address != ""),
		fieldOf("Name", address.Name != nil),
	}}
}
