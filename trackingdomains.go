package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const trackingDomainRoute = "/v1/tracking-domains/{id}"

// TrackingDomainsResource adds, checks and removes the hosts that tracked
// links and the open pixel use, such as links.example.se. A tracking domain
// is a subdomain of a verified sending domain of the account. New mail from
// that sending domain uses the host once its CNAME record is right and its
// certificate works.
type TrackingDomainsResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateTrackingDomainRequest is a host to claim, as
// [TrackingDomainsResource.Create] takes it.
type CreateTrackingDomainRequest struct {
	// Host is the host that tracked links and the open pixel use, such as
	// links.example.se: a subdomain of a verified sending domain of the
	// account.
	Host string `json:"host"`
}

// TrackingDomainList is every tracking domain of the account, as
// [TrackingDomainsResource.List] returns it.
type TrackingDomainList struct {
	// TrackingDomains holds the account's tracking domains.
	TrackingDomains []TrackingDomain `json:"trackingDomains"`
}

// TrackingDomain is a host that tracked links and the open pixel use, the
// record that it needs, and what the last check found.
type TrackingDomain struct {
	// TrackingDomainID is the tracking domain's id, which the other calls of
	// [TrackingDomainsResource] take.
	TrackingDomainID string `json:"trackingDomainId"`
	// SendingDomainID is the sending domain whose new mail will use the
	// host, or nil once that domain is deleted.
	SendingDomainID *string `json:"sendingDomainId"`
	// Host is the host, in lower case, and an internationalised one in its
	// xn-- form.
	Host string `json:"host"`
	// State says where the host stands.
	State TrackingDomainState `json:"state"`
	// CreatedAt is when the host was claimed, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// LastCheckedAt is when the records were last looked up, in UTC, or nil
	// before the first check.
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	// CertificateReadyAt is when the host's certificate was proved to work,
	// in UTC, or nil before that.
	CertificateReadyAt *time.Time `json:"certificateReadyAt"`
	// FailingSince is when a check first found the records wrong on a host
	// whose records had been right, in UTC, or nil unless the host is in that
	// warning or past it.
	FailingSince *time.Time `json:"failingSince"`
	// ExpiresAt is when a host whose records have never been right goes, in
	// UTC, or nil once they have been right.
	ExpiresAt *time.Time `json:"expiresAt"`
	// CNAME is the CNAME record to create, and what the last check found.
	CNAME TrackingCNAMERecord `json:"cname"`
	// CAA says whether CAA records let Let's Encrypt issue the host's
	// certificate.
	CAA TrackingCAAResult `json:"caa"`
}

// TrackingCNAMERecord is the CNAME record that a tracking domain needs at
// its DNS provider, and what the last check found.
type TrackingCNAMERecord struct {
	// Type is the record's type, [TrackingCNAMERecordTypeCNAME].
	Type TrackingCNAMERecordType `json:"type"`
	// Host is the name to create the record under, which is the tracking
	// domain's host.
	Host string `json:"host"`
	// Value is the name that the record must point at.
	Value string `json:"value"`
	// Check is what the last check of the record found, or nil before the
	// first.
	Check *TrackingCNAMECheck `json:"check"`
}

// TrackingCAAResult says whether the CAA records on a tracking domain's
// host, or on its nearest parent that has any, let Let's Encrypt issue the
// host's certificate. When they do not, Record gives the record to add.
type TrackingCAAResult struct {
	// Check is what the last check of the CAA records found, or nil before
	// the first.
	Check *TrackingCAACheck `json:"check"`
	// Record is the CAA record that lets the certificate be issued, or nil
	// unless the check found a problem.
	Record *TrackingCAARecord `json:"record"`
}

// TrackingCAARecord is a CAA record to add beside the ones in the way, so
// that Let's Encrypt may issue a tracking domain's certificate.
type TrackingCAARecord struct {
	// Type is the record's type, [TrackingCAARecordTypeCAA].
	Type TrackingCAARecordType `json:"type"`
	// Host is the name that holds the CAA records in the way, which the
	// record goes under.
	Host string `json:"host"`
	// Value is the record to add beside them.
	Value string `json:"value"`
}

// Create claims a host under a verified sending domain of the account, and
// returns the CNAME record to create at the domain's DNS provider. If a proxy
// sits in front of the DNS, as Cloudflare's does, switch it off for this
// record. A host whose records are not right within 7 days goes.
//
// A host that the account has already, or a second host on the same sending
// domain, fails with [ErrorCodeTrackingDomainExists], whose
// [Error.ExistingID] gives that host. A host that another account holds,
// while its sending domain stays verified, fails with
// [ErrorCodeTrackingHostTaken]. An account that has as many tracking domains
// as it may fails with [ErrorCodeTrackingDomainLimit].
//
// A host that is a sending domain itself fails with
// [ErrorCodeTrackingHostIsSendingDomain], and one under no verified sending
// domain of the account with [ErrorCodeTrackingHostNotVerified]. A name of
// Sendora's own, or one that holds a domain's return path, fails with
// [ErrorCodeDomainReserved], and one that is no domain name with
// [ErrorCodeInvalidRequest].
//
// Create is never repeated after a failure that may have taken effect, since
// the first may have claimed the host. Trying again then fails with
// [ErrorCodeTrackingDomainExists], which names the host. Create fails with
// an error that wraps [ErrInvalidArgument], before any request, when a
// string of the request is not UTF-8.
func (resource TrackingDomainsResource) Create(ctx context.Context, request CreateTrackingDomainRequest,
	options ...CallOption,
) (*TrackingDomain, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	created, err := call{operation: "TrackingDomains.Create", method: http.MethodPost, route: "/v1/tracking-domains",
		body: body}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TrackingDomain](ctx, resource.calls(), created)
}

// List returns every tracking domain of the account, with what the last
// check of each found.
func (resource TrackingDomainsResource) List(ctx context.Context, options ...CallOption,
) (*TrackingDomainList, error) {
	request, err := call{operation: "TrackingDomains.List", method: http.MethodGet, route: "/v1/tracking-domains",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TrackingDomainList](ctx, resource.calls(), request)
}

// Get returns one tracking domain of the account, with what the last check
// found. An id that is no tracking domain of the account fails with
// [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when trackingDomainID is empty, . or .., or not UTF-8.
func (resource TrackingDomainsResource) Get(ctx context.Context, trackingDomainID string, options ...CallOption,
) (*TrackingDomain, error) {
	escaped, err := segment("trackingDomainID", trackingDomainID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "TrackingDomains.Get", method: http.MethodGet, route: trackingDomainRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TrackingDomain](ctx, resource.calls(), request)
}

// Verify looks the CNAME record and the CAA records up now, rather than
// waiting for Sendora's own check, and returns the tracking domain as it then
// stands. A lookup that fails at the resolver changes nothing. A check that
// starts a warning mails the account's administrators, as Sendora's own
// checks do. A check repeated after its answer was lost looks the records up
// once more. An id that is no tracking domain of the account fails with
// [ErrorCodeNotFound].
//
// Verify fails with an error that wraps [ErrInvalidArgument], before any
// request, when trackingDomainID is empty, . or .., or not UTF-8.
func (resource TrackingDomainsResource) Verify(ctx context.Context, trackingDomainID string,
	options ...CallOption,
) (*TrackingDomain, error) {
	escaped, err := segment("trackingDomainID", trackingDomainID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "TrackingDomains.Verify", method: http.MethodPost,
		route: "/v1/tracking-domains/{id}/verify", ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TrackingDomain](ctx, resource.calls(), request)
}

// Delete removes a tracking domain, and new mail stops using the host at
// once. Links in mail already sent keep working while the CNAME record points
// at Sendora, so keep the record for as long as those links matter. An id
// that is no tracking domain of the account fails with [ErrorCodeNotFound],
// as does a delete repeated after its answer was lost, since the first took
// effect.
//
// Delete fails with an error that wraps [ErrInvalidArgument], before any
// request, when trackingDomainID is empty, . or .., or not UTF-8.
func (resource TrackingDomainsResource) Delete(ctx context.Context, trackingDomainID string,
	options ...CallOption,
) error {
	escaped, err := segment("trackingDomainID", trackingDomainID)
	if err != nil {
		return err
	}

	removed, err := call{operation: "TrackingDomains.Delete", method: http.MethodDelete, route: trackingDomainRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), removed)
}

// Format prints the type alone under every verb.
func (resource TrackingDomainsResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource TrackingDomainsResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (TrackingDomainsResource) shown() shown {
	return shown{typeName: "TrackingDomainsResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request CreateTrackingDomainRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateTrackingDomainRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateTrackingDomainRequest) shown() shown {
	return shown{typeName: "CreateTrackingDomainRequest", fields: []field{fieldOf("Host", request.Host != "")}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (list TrackingDomainList) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list TrackingDomainList) LogValue() slog.Value {
	return list.shown().logValue()
}

func (list TrackingDomainList) shown() shown {
	return shown{typeName: "TrackingDomainList", fields: []field{
		fieldOf("TrackingDomains", list.TrackingDomains != nil),
	}}
}

// Format prints the type, the ids of the tracking domain and of its sending
// domain and the names of the other fields set, never their values, under
// every verb. So neither the host, which names the customer, nor a record
// shows.
func (domain TrackingDomain) Format(state fmt.State, verb rune) {
	domain.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (domain TrackingDomain) LogValue() slog.Value {
	return domain.shown().logValue()
}

func (domain TrackingDomain) shown() shown {
	return shown{
		typeName: "TrackingDomain",
		named: ids(valueOf("TrackingDomainID", domain.TrackingDomainID),
			valueOf("SendingDomainID", held(domain.SendingDomainID))),
		fields: []field{
			fieldOf("Host", domain.Host != ""),
			fieldOf("State", domain.State != ""),
			fieldOf("CreatedAt", !domain.CreatedAt.IsZero()),
			fieldOf("LastCheckedAt", domain.LastCheckedAt != nil),
			fieldOf("CertificateReadyAt", domain.CertificateReadyAt != nil),
			fieldOf("FailingSince", domain.FailingSince != nil),
			fieldOf("ExpiresAt", domain.ExpiresAt != nil),
			fieldOf("CNAME", domain.CNAME != TrackingCNAMERecord{}),
			fieldOf("CAA", domain.CAA != TrackingCAAResult{}),
		},
	}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (record TrackingCNAMERecord) Format(state fmt.State, verb rune) {
	record.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (record TrackingCNAMERecord) LogValue() slog.Value {
	return record.shown().logValue()
}

func (record TrackingCNAMERecord) shown() shown {
	return shown{typeName: "TrackingCNAMERecord", fields: []field{
		fieldOf("Type", record.Type != ""),
		fieldOf("Host", record.Host != ""),
		fieldOf("Value", record.Value != ""),
		fieldOf("Check", record.Check != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (result TrackingCAAResult) Format(state fmt.State, verb rune) {
	result.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (result TrackingCAAResult) LogValue() slog.Value {
	return result.shown().logValue()
}

func (result TrackingCAAResult) shown() shown {
	return shown{typeName: "TrackingCAAResult", fields: []field{
		fieldOf("Check", result.Check != nil),
		fieldOf("Record", result.Record != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (record TrackingCAARecord) Format(state fmt.State, verb rune) {
	record.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (record TrackingCAARecord) LogValue() slog.Value {
	return record.shown().logValue()
}

func (record TrackingCAARecord) shown() shown {
	return shown{typeName: "TrackingCAARecord", fields: []field{
		fieldOf("Type", record.Type != ""),
		fieldOf("Host", record.Host != ""),
		fieldOf("Value", record.Value != ""),
	}}
}
