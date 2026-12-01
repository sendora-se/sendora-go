package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// InboundDomainsResource claims, checks and removes the domains of the
// customer's own that the key's server receives on. Mail to any address on
// such a domain arrives on its inbound stream, once an MX record and a TXT
// record are in place.
type InboundDomainsResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateInboundDomainRequest is a domain of the customer's own for an
// inbound stream to receive on, as [InboundDomainsResource.Create] takes it.
// Every address on the domain arrives on the stream, whatever its local
// part, so choose a domain that receives no other mail, such as a subdomain.
type CreateInboundDomainRequest struct {
	// StreamID is the inbound stream of the server that receives the
	// domain's mail.
	StreamID string `json:"streamId"`
	// Domain is the domain, such as post.example.se.
	Domain string `json:"domain"`
}

// InboundDomainList is every inbound domain of the server, as
// [InboundDomainsResource.List] returns it.
type InboundDomainList struct {
	// Domains holds the server's inbound domains.
	Domains []InboundDomain `json:"domains"`
}

// InboundDomain is a domain of the customer's own that an inbound stream
// receives on, and the two DNS records that it needs.
type InboundDomain struct {
	// InboundDomainID is the domain's id, which the other calls of
	// [InboundDomainsResource] take.
	InboundDomainID string `json:"inboundDomainId"`
	// StreamID is the inbound stream that the domain's mail arrives on.
	StreamID string `json:"streamId"`
	// Domain is the domain, in lower case, and an internationalised one in
	// its xn-- form.
	Domain string `json:"domain"`
	// Verified reports whether both records are in place. Only then is mail
	// to the domain accepted.
	Verified bool `json:"verified"`
	// CreatedAt is when the domain was claimed, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// LastCheckedAt is when the records were last looked up, in UTC, or nil
	// before the first check.
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	// UnverifiedAt is when a verified domain lost its records, in UTC, or nil
	// while it keeps them. Mail to it is deferred for 72 hours from then,
	// and refused after, until the records are back.
	UnverifiedAt *time.Time `json:"unverifiedAt"`
	// MX is the MX record that brings the domain's mail to Sendora, at any
	// priority.
	MX MXRecord `json:"mx"`
	// TXT is the TXT record that proves the claim, with a value that only
	// the account was shown.
	TXT TXTRecord `json:"txt"`
}

// VerifiedInboundDomain is an inbound domain as it stands after a check,
// and what each lookup of the check found.
type VerifiedInboundDomain struct {
	// InboundDomainID is the domain's id, which the other calls of
	// [InboundDomainsResource] take.
	InboundDomainID string `json:"inboundDomainId"`
	// StreamID is the inbound stream that the domain's mail arrives on.
	StreamID string `json:"streamId"`
	// Domain is the domain, in lower case, and an internationalised one in
	// its xn-- form.
	Domain string `json:"domain"`
	// Verified reports whether both records are in place. Only then is mail
	// to the domain accepted.
	Verified bool `json:"verified"`
	// CreatedAt is when the domain was claimed, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// LastCheckedAt is when the records were last looked up, in UTC, which
	// is this check.
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	// UnverifiedAt is when a verified domain lost its records, in UTC, or nil
	// while it keeps them. Mail to it is deferred for 72 hours from then,
	// and refused after, until the records are back.
	UnverifiedAt *time.Time `json:"unverifiedAt"`
	// MX is the MX record that brings the domain's mail to Sendora, at any
	// priority.
	MX MXRecord `json:"mx"`
	// TXT is the TXT record that proves the claim, with a value that only
	// the account was shown.
	TXT TXTRecord `json:"txt"`
	// Check holds what each lookup of this check found.
	Check InboundDomainCheck `json:"check"`
}

// InboundDomainCheck is what each lookup of an inbound domain's check
// found.
type InboundDomainCheck struct {
	// MX is what the lookup of the MX record found.
	MX RecordCheck `json:"mx"`
	// TXT is what the lookup of the TXT record found. It is a mismatch too
	// while another account holds the domain verified.
	TXT RecordCheck `json:"txt"`
}

// Create claims a domain for an inbound stream, and returns the two records
// to create at the domain's DNS provider: an MX record that brings its mail
// to Sendora, and a TXT record that proves the claim. Mail to the domain is
// accepted once a check finds both, which Sendora runs by itself and
// [InboundDomainsResource.Verify] runs at once.
//
// A stream that has a domain already fails with
// [ErrorCodeInboundDomainExists], whose [Error.ExistingID] gives that
// domain, as does a domain that another account holds verified, with no id.
// A StreamID that names no inbound stream of the server fails with
// [ErrorCodeStreamNotFound], an archived one with [ErrorCodeStreamArchived],
// a domain of Sendora's own with [ErrorCodeDomainReserved], and one that is
// no domain name with [ErrorCodeInvalidRequest].
//
// Create is never repeated after a failure that may have taken effect, since
// the first may have claimed the domain. Look for it with
// [InboundDomainsResource.List] before trying again. Create fails with an
// error that wraps [ErrInvalidArgument], before any request, when a string of
// the request is not UTF-8.
func (resource InboundDomainsResource) Create(ctx context.Context, request CreateInboundDomainRequest,
	options ...CallOption,
) (*InboundDomain, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	created, err := call{operation: "InboundDomains.Create", method: http.MethodPost, route: "/v1/inbound/domains",
		body: body}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[InboundDomain](ctx, resource.calls(), created)
}

// List returns every inbound domain of the server, with the state of its
// records.
func (resource InboundDomainsResource) List(ctx context.Context, options ...CallOption,
) (*InboundDomainList, error) {
	request, err := call{operation: "InboundDomains.List", method: http.MethodGet, route: "/v1/inbound/domains",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[InboundDomainList](ctx, resource.calls(), request)
}

// Get returns one inbound domain of the server, with the state of its
// records. An id that is no inbound domain of the server fails with
// [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when inboundDomainID is empty, . or .., or not UTF-8.
func (resource InboundDomainsResource) Get(ctx context.Context, inboundDomainID string, options ...CallOption,
) (*InboundDomain, error) {
	escaped, err := segment("inboundDomainID", inboundDomainID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "InboundDomains.Get", method: http.MethodGet, route: "/v1/inbound/domains/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[InboundDomain](ctx, resource.calls(), request)
}

// Verify looks both records up now, rather than waiting for Sendora's own
// check, and returns the domain as it then stands with what each lookup
// found. Mail to the domain is accepted within a minute of a check that
// finds both records. A check repeated after its answer was lost looks them
// up once more. An id that is no inbound domain of the server fails with
// [ErrorCodeNotFound].
//
// Verify fails with an error that wraps [ErrInvalidArgument], before any
// request, when inboundDomainID is empty, . or .., or not UTF-8.
func (resource InboundDomainsResource) Verify(ctx context.Context, inboundDomainID string, options ...CallOption,
) (*VerifiedInboundDomain, error) {
	escaped, err := segment("inboundDomainID", inboundDomainID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "InboundDomains.Verify", method: http.MethodPost,
		route: "/v1/inbound/domains/{id}/verify", ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[VerifiedInboundDomain](ctx, resource.calls(), request)
}

// Delete removes an inbound domain. Mail to it is refused from then on, and
// the domain is free for another claim, while the mail that it brought stays
// on the stream. An id that is no inbound domain of the server fails with
// [ErrorCodeNotFound], as does a delete repeated after its answer was lost,
// since the first took effect.
//
// Delete fails with an error that wraps [ErrInvalidArgument], before any
// request, when inboundDomainID is empty, . or .., or not UTF-8.
func (resource InboundDomainsResource) Delete(ctx context.Context, inboundDomainID string,
	options ...CallOption,
) error {
	escaped, err := segment("inboundDomainID", inboundDomainID)
	if err != nil {
		return err
	}

	removed, err := call{operation: "InboundDomains.Delete", method: http.MethodDelete,
		route: "/v1/inbound/domains/{id}", ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), removed)
}

// Format prints the type alone under every verb.
func (resource InboundDomainsResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource InboundDomainsResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (InboundDomainsResource) shown() shown {
	return shown{typeName: "InboundDomainsResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request CreateInboundDomainRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateInboundDomainRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateInboundDomainRequest) shown() shown {
	return shown{typeName: "CreateInboundDomainRequest", fields: []field{
		fieldOf("StreamID", request.StreamID != ""),
		fieldOf("Domain", request.Domain != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (list InboundDomainList) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list InboundDomainList) LogValue() slog.Value {
	return list.shown().logValue()
}

func (list InboundDomainList) shown() shown {
	return shown{typeName: "InboundDomainList", fields: []field{fieldOf("Domains", list.Domains != nil)}}
}

// Format prints the type, the ids of the domain and its stream and the
// names of the other fields set, never their values, under every verb. So
// neither the domain, which names the customer, nor a record shows.
func (domain InboundDomain) Format(state fmt.State, verb rune) {
	domain.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (domain InboundDomain) LogValue() slog.Value {
	return domain.shown().logValue()
}

func (domain InboundDomain) shown() shown {
	return shown{
		typeName: "InboundDomain",
		named:    ids(valueOf("InboundDomainID", domain.InboundDomainID), valueOf("StreamID", domain.StreamID)),
		fields: []field{
			fieldOf("Domain", domain.Domain != ""),
			fieldOf("Verified", domain.Verified),
			fieldOf("CreatedAt", !domain.CreatedAt.IsZero()),
			fieldOf("LastCheckedAt", domain.LastCheckedAt != nil),
			fieldOf("UnverifiedAt", domain.UnverifiedAt != nil),
			fieldOf("MX", domain.MX != MXRecord{}),
			fieldOf("TXT", domain.TXT != TXTRecord{}),
		},
	}
}

// Format prints the type, the ids of the domain and its stream and the
// names of the other fields set, never their values, under every verb. So
// neither the domain, which names the customer, nor a record shows.
func (verified VerifiedInboundDomain) Format(state fmt.State, verb rune) {
	verified.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (verified VerifiedInboundDomain) LogValue() slog.Value {
	return verified.shown().logValue()
}

func (verified VerifiedInboundDomain) shown() shown {
	return shown{
		typeName: "VerifiedInboundDomain",
		named:    ids(valueOf("InboundDomainID", verified.InboundDomainID), valueOf("StreamID", verified.StreamID)),
		fields: []field{
			fieldOf("Domain", verified.Domain != ""),
			fieldOf("Verified", verified.Verified),
			fieldOf("CreatedAt", !verified.CreatedAt.IsZero()),
			fieldOf("LastCheckedAt", verified.LastCheckedAt != nil),
			fieldOf("UnverifiedAt", verified.UnverifiedAt != nil),
			fieldOf("MX", verified.MX != MXRecord{}),
			fieldOf("TXT", verified.TXT != TXTRecord{}),
			fieldOf("Check", verified.Check != InboundDomainCheck{}),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (check InboundDomainCheck) Format(state fmt.State, verb rune) {
	check.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (check InboundDomainCheck) LogValue() slog.Value {
	return check.shown().logValue()
}

func (check InboundDomainCheck) shown() shown {
	return shown{typeName: "InboundDomainCheck", fields: []field{
		fieldOf("MX", check.MX != ""),
		fieldOf("TXT", check.TXT != ""),
	}}
}
