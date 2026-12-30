package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	domainRoute     = "/v1/domains/{id}"
	newDKIMKeyRoute = "/v1/domains/{id}/new-dkim-key"
)

// DomainsResource adds, changes, checks and removes the domains that the
// account sends from. Once a domain's two DNS records are in place, every
// server of the account sends from it, except one that is locked to other
// domains.
type DomainsResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateDomainRequest is a domain to send from, as [DomainsResource.Create]
// takes it.
type CreateDomainRequest struct {
	// Domain is the domain that mail is sent from, such as example.se.
	Domain string `json:"domain"`
	// RequireTLS says whether the domain's mail goes over TLS or not at all.
	// When true, which new(true) sets, an email that the receiving mail
	// server cannot take over TLS bounces. When false or nil, TLS is used
	// wherever that server offers it.
	RequireTLS *bool `json:"requireTls,omitzero"`
}

// UpdateDomainRequest is a change to a sending domain, as
// [DomainsResource.Update] takes it.
type UpdateDomainRequest struct {
	// RequireTLS says whether the domain's mail goes over TLS or not at all.
	// When true, which new(true) sets, an email that the receiving mail
	// server cannot take over TLS bounces. When false, TLS is used wherever
	// that server offers it. The API refuses nil, so a change that leaves
	// the field out never ends the demand.
	RequireTLS *bool `json:"requireTls"`
}

// DomainList is every sending domain of the account, as
// [DomainsResource.List] returns it.
type DomainList struct {
	// Domains holds the account's sending domains.
	Domains []SendingDomain `json:"domains"`
}

// SendingDomain is a domain that the account sends from, and the two DNS
// records that it needs. Once both records are in place, every server of the
// account may send from it, except one that is locked to other domains.
type SendingDomain struct {
	// DomainID is the domain's id, which the other calls of [DomainsResource]
	// take.
	DomainID string `json:"domainId"`
	// Domain is the domain that mail is sent from, in lower case, and an
	// internationalised one in its xn-- form.
	Domain string `json:"domain"`
	// Verified reports whether both records count as found. Only then may
	// mail go out. A lookup that fails at the resolver never changes it, and
	// a record found missing on a verified domain starts a warning of 24
	// hours, through which the domain stays verified.
	Verified bool `json:"verified"`
	// CreatedAt is when the domain was added, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// LastCheckedAt is when the records were last looked up, in UTC, or nil
	// before the first check.
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	// FailingSince is when a check first found a record of the verified
	// domain missing or wrong, in UTC, or nil unless the domain is in that
	// warning. Mail keeps going out, and the records are looked up hourly.
	// The first check 24 hours later that still misses one ends the
	// verification.
	FailingSince *time.Time `json:"failingSince"`
	// ReturnPath is the CNAME record of the return path, which also
	// satisfies SPF.
	ReturnPath CNAMERecord `json:"returnPath"`
	// DKIM is the TXT record that holds the domain's DKIM public key.
	DKIM TXTRecord `json:"dkim"`
	// NewDKIM is the TXT record of a new DKIM key that waits for it, or nil.
	// The key in DKIM goes on signing the domain's mail until Sendora finds
	// this record. Then this key signs and stands in DKIM.
	NewDKIM *NewDKIMRecord `json:"newDkim"`
	// OldDKIM holds the TXT records of earlier DKIM keys, the oldest first.
	// Mail signed with such a key may still be on its way, so its record must
	// stay until its KeepUntil. An entry goes once Sendora finds that its
	// record is gone.
	OldDKIM OldDKIMRecords `json:"oldDkim"`
	// RequireTLS reports whether the domain's mail goes over TLS or not at
	// all. When true, an email that the receiving mail server cannot take
	// over TLS bounces. When false, TLS is used wherever that server offers
	// it.
	RequireTLS bool `json:"requireTls"`
}

// VerifiedDomain is a sending domain as it stands after a check, and what
// each lookup of the check found.
type VerifiedDomain struct {
	// DomainID is the domain's id, which the other calls of [DomainsResource]
	// take.
	DomainID string `json:"domainId"`
	// Domain is the domain that mail is sent from, in lower case, and an
	// internationalised one in its xn-- form.
	Domain string `json:"domain"`
	// Verified reports whether both records count as found. Only then may
	// mail go out. A lookup that fails at the resolver never changes it, and
	// a record found missing on a verified domain starts a warning of 24
	// hours, through which the domain stays verified.
	Verified bool `json:"verified"`
	// CreatedAt is when the domain was added, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// LastCheckedAt is when the records were last looked up, in UTC, which
	// is this check.
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	// FailingSince is when a check first found a record of the verified
	// domain missing or wrong, in UTC, or nil unless the domain is in that
	// warning. Mail keeps going out, and the records are looked up hourly.
	// The first check 24 hours later that still misses one ends the
	// verification.
	FailingSince *time.Time `json:"failingSince"`
	// ReturnPath is the CNAME record of the return path, which also
	// satisfies SPF.
	ReturnPath CNAMERecord `json:"returnPath"`
	// DKIM is the TXT record that holds the domain's DKIM public key.
	DKIM TXTRecord `json:"dkim"`
	// NewDKIM is the TXT record of a new DKIM key that waits for it, or nil.
	// The key in DKIM goes on signing the domain's mail until Sendora finds
	// this record. Then this key signs and stands in DKIM.
	NewDKIM *NewDKIMRecord `json:"newDkim"`
	// OldDKIM holds the TXT records of earlier DKIM keys, the oldest first.
	// Mail signed with such a key may still be on its way, so its record must
	// stay until its KeepUntil. An entry goes once Sendora finds that its
	// record is gone.
	OldDKIM OldDKIMRecords `json:"oldDkim"`
	// RequireTLS reports whether the domain's mail goes over TLS or not at
	// all. When true, an email that the receiving mail server cannot take
	// over TLS bounces. When false, TLS is used wherever that server offers
	// it.
	RequireTLS bool `json:"requireTls"`
	// Check holds what each lookup of this check found.
	Check DomainCheck `json:"check"`
}

// DomainCheck is what each lookup of a sending domain's check found.
type DomainCheck struct {
	// ReturnPath is what the lookup of the return path's CNAME record found.
	ReturnPath RecordCheck `json:"returnPath"`
	// DKIM is what the lookup of the DKIM key's TXT record found.
	DKIM RecordCheck `json:"dkim"`
	// NewDKIM is what the lookup of a new DKIM key's TXT record found, or nil
	// when no new key waits, or no longer does since this check found its
	// record.
	NewDKIM *RecordCheck `json:"newDkim"`
}

// Create adds a domain with a DKIM key of its own, and returns the two
// records to create at the domain's DNS provider: a CNAME record for the
// return path and a TXT record for the DKIM key. Mail may go out from the
// domain once a check finds both, which Sendora runs by itself and
// [DomainsResource.Verify] runs at once.
//
// A domain that the account has already fails with [ErrorCodeDomainExists],
// whose [Error.ExistingID] gives that domain. An account that has as many
// unverified domains as it may fails with [ErrorCodeUnverifiedDomainLimit],
// whose [Error.Max] gives how many, and a name that is no domain name with
// [ErrorCodeInvalidRequest].
//
// Create is never repeated after a failure that may have taken effect, since
// the first may have added the domain. Trying again then fails with
// [ErrorCodeDomainExists], which names the domain. Create fails with an
// error that wraps [ErrInvalidArgument], before any request, when a string
// of the request is not UTF-8.
func (resource DomainsResource) Create(ctx context.Context, request CreateDomainRequest, options ...CallOption,
) (*SendingDomain, error) {
	return resource.written(ctx, call{operation: "Domains.Create", method: http.MethodPost, route: "/v1/domains"},
		request, options)
}

// List returns every sending domain of the account, with the state of its
// records.
func (resource DomainsResource) List(ctx context.Context, options ...CallOption) (*DomainList, error) {
	request, err := call{operation: "Domains.List", method: http.MethodGet, route: "/v1/domains",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[DomainList](ctx, resource.calls(), request)
}

// Get returns one sending domain of the account, with the state of its
// records. An id that is no domain of the account fails with
// [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when domainID is empty, . or .., or not UTF-8.
func (resource DomainsResource) Get(ctx context.Context, domainID string, options ...CallOption,
) (*SendingDomain, error) {
	escaped, err := segment("domainID", domainID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Domains.Get", method: http.MethodGet, route: domainRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[SendingDomain](ctx, resource.calls(), request)
}

// Update sets whether mail from the domain goes over TLS or not at all. The
// change holds for every email accepted from then on, whichever server, key
// or stream sends it. An email accepted before keeps what held then. A
// change that sets nothing fails with [ErrorCodeInvalidRequest], and an id
// that is no domain of the account with [ErrorCodeNotFound].
//
// Update fails with an error that wraps [ErrInvalidArgument], before any
// request, when domainID is empty, . or .., or not UTF-8.
func (resource DomainsResource) Update(ctx context.Context, domainID string, request UpdateDomainRequest,
	options ...CallOption,
) (*SendingDomain, error) {
	escaped, err := segment("domainID", domainID)
	if err != nil {
		return nil, err
	}

	return resource.written(ctx, call{operation: "Domains.Update", method: http.MethodPatch, route: domainRoute,
		ids: []string{escaped}, idempotent: true}, request, options)
}

// Verify looks the records up now, rather than waiting for Sendora's own
// check, and returns the domain as it then stands with what each lookup
// found. A lookup that fails at the resolver changes nothing. A check that
// starts the warning of a verified domain, or ends its verification, mails
// the account's administrators, as Sendora's own checks do. A new DKIM key
// signs from the check that finds its record. A check repeated after its
// answer was lost looks the records up once more. An id that is no domain of
// the account fails with [ErrorCodeNotFound].
//
// Verify fails with an error that wraps [ErrInvalidArgument], before any
// request, when domainID is empty, . or .., or not UTF-8.
func (resource DomainsResource) Verify(ctx context.Context, domainID string, options ...CallOption,
) (*VerifiedDomain, error) {
	escaped, err := segment("domainID", domainID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Domains.Verify", method: http.MethodPost, route: "/v1/domains/{id}/verify",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[VerifiedDomain](ctx, resource.calls(), request)
}

// CreateNewDKIMKey creates a new DKIM key beside the one that signs the
// domain's mail, the first step to rotate the key. Add the DNS record in the
// domain's NewDKIM, and leave the record that is there. Sendora looks for the
// new one at least once an hour, and [DomainsResource.Verify] looks now. From
// the check that finds it, the new key signs and the old key is gone.
//
// If a new key waited already, NewDKIM holds that one. An id that is no
// domain of the account fails with [ErrorCodeNotFound].
//
// CreateNewDKIMKey fails with an error that wraps [ErrInvalidArgument],
// before any request, when domainID is empty, . or .., or not UTF-8.
func (resource DomainsResource) CreateNewDKIMKey(ctx context.Context, domainID string, options ...CallOption,
) (*SendingDomain, error) {
	escaped, err := segment("domainID", domainID)
	if err != nil {
		return nil, err
	}

	// While a new key waits, a repeat answers that same key.
	request, err := call{operation: "Domains.CreateNewDKIMKey", method: http.MethodPost, route: newDKIMKeyRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[SendingDomain](ctx, resource.calls(), request)
}

// DeleteNewDKIMKey deletes the new DKIM key while it waits for its DNS
// record. The key that signs goes on signing. The call fails with
// [ErrorCodeNotFound] when the account has no domain with the id, or no new
// key waits, such as when it signs already. So does a delete repeated after
// its answer was lost, since the first took effect.
//
// DeleteNewDKIMKey fails with an error that wraps [ErrInvalidArgument],
// before any request, when domainID is empty, . or .., or not UTF-8.
func (resource DomainsResource) DeleteNewDKIMKey(ctx context.Context, domainID string, options ...CallOption) error {
	escaped, err := segment("domainID", domainID)
	if err != nil {
		return err
	}

	dropped, err := call{operation: "Domains.DeleteNewDKIMKey", method: http.MethodDelete, route: newDKIMKeyRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), dropped)
}

// Delete removes a sending domain. Mail from it is refused from then on, and
// its DKIM key is gone. An id that is no domain of the account fails with
// [ErrorCodeNotFound], as does a delete repeated after its answer was lost,
// since the first took effect.
//
// Delete fails with an error that wraps [ErrInvalidArgument], before any
// request, when domainID is empty, . or .., or not UTF-8.
func (resource DomainsResource) Delete(ctx context.Context, domainID string, options ...CallOption) error {
	escaped, err := segment("domainID", domainID)
	if err != nil {
		return err
	}

	removed, err := call{operation: "Domains.Delete", method: http.MethodDelete, route: domainRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), removed)
}

// Format prints the type alone under every verb.
func (resource DomainsResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource DomainsResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (resource DomainsResource) written(ctx context.Context, unwritten call, request any, options []CallOption,
) (*SendingDomain, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	unwritten.body = body

	written, err := unwritten.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[SendingDomain](ctx, resource.calls(), written)
}

func (DomainsResource) shown() shown {
	return shown{typeName: "DomainsResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request CreateDomainRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateDomainRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateDomainRequest) shown() shown {
	return shown{typeName: "CreateDomainRequest", fields: []field{
		fieldOf("Domain", request.Domain != ""),
		fieldOf("RequireTLS", request.RequireTLS != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request UpdateDomainRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request UpdateDomainRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request UpdateDomainRequest) shown() shown {
	return shown{typeName: "UpdateDomainRequest", fields: []field{fieldOf("RequireTLS", request.RequireTLS != nil)}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (list DomainList) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list DomainList) LogValue() slog.Value {
	return list.shown().logValue()
}

func (list DomainList) shown() shown {
	return shown{typeName: "DomainList", fields: []field{fieldOf("Domains", list.Domains != nil)}}
}

// Format prints the type, the domain's id and the names of the other fields
// set, never their values, under every verb. So neither the domain, which
// names the customer, nor a record shows.
func (domain SendingDomain) Format(state fmt.State, verb rune) {
	domain.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (domain SendingDomain) LogValue() slog.Value {
	return domain.shown().logValue()
}

func (domain SendingDomain) shown() shown {
	return shown{typeName: "SendingDomain", named: ids(valueOf("DomainID", domain.DomainID)), fields: []field{
		fieldOf("Domain", domain.Domain != ""),
		fieldOf("Verified", domain.Verified),
		fieldOf("CreatedAt", !domain.CreatedAt.IsZero()),
		fieldOf("LastCheckedAt", domain.LastCheckedAt != nil),
		fieldOf("FailingSince", domain.FailingSince != nil),
		fieldOf("ReturnPath", domain.ReturnPath != CNAMERecord{}),
		fieldOf("DKIM", domain.DKIM != TXTRecord{}),
		fieldOf("NewDKIM", domain.NewDKIM != nil),
		fieldOf("OldDKIM", domain.OldDKIM != OldDKIMRecords{}),
		fieldOf("RequireTLS", domain.RequireTLS),
	}}
}

// Format prints the type, the domain's id and the names of the other fields
// set, never their values, under every verb. So neither the domain, which
// names the customer, nor a record shows.
func (verified VerifiedDomain) Format(state fmt.State, verb rune) {
	verified.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (verified VerifiedDomain) LogValue() slog.Value {
	return verified.shown().logValue()
}

func (verified VerifiedDomain) shown() shown {
	return shown{typeName: "VerifiedDomain", named: ids(valueOf("DomainID", verified.DomainID)), fields: []field{
		fieldOf("Domain", verified.Domain != ""),
		fieldOf("Verified", verified.Verified),
		fieldOf("CreatedAt", !verified.CreatedAt.IsZero()),
		fieldOf("LastCheckedAt", verified.LastCheckedAt != nil),
		fieldOf("FailingSince", verified.FailingSince != nil),
		fieldOf("ReturnPath", verified.ReturnPath != CNAMERecord{}),
		fieldOf("DKIM", verified.DKIM != TXTRecord{}),
		fieldOf("NewDKIM", verified.NewDKIM != nil),
		fieldOf("OldDKIM", verified.OldDKIM != OldDKIMRecords{}),
		fieldOf("RequireTLS", verified.RequireTLS),
		fieldOf("Check", verified.Check != DomainCheck{}),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (check DomainCheck) Format(state fmt.State, verb rune) {
	check.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (check DomainCheck) LogValue() slog.Value {
	return check.shown().logValue()
}

func (check DomainCheck) shown() shown {
	return shown{typeName: "DomainCheck", fields: []field{
		fieldOf("ReturnPath", check.ReturnPath != ""),
		fieldOf("DKIM", check.DKIM != ""),
		fieldOf("NewDKIM", check.NewDKIM != nil),
	}}
}
