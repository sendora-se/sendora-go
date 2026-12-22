package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// ThisServerResource reads the server that the key belongs to.
type ThisServerResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// OwnServer is the server that the key belongs to, as
// [ThisServerResource.Get] returns it: its mode, its limits with their use,
// and the domains that it may send from.
type OwnServer struct {
	// ServerID is the server's id.
	ServerID string `json:"serverId"`
	// Name is the server's name, which no other server of the account has.
	Name string `json:"name"`
	// Mode says whether the server delivers.
	Mode ServerMode `json:"mode"`
	// CreatedAt is when the server was made, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// SendsFrom says whether the server sends from every verified domain of
	// the account, or is locked to some of them.
	SendsFrom SendsFrom `json:"sendsFrom"`
	// ChosenDomains holds the domains that a locked server may send from,
	// each once it is verified, sorted by name. It is empty for a server that
	// sends from all of them. It is empty too on a locked server whose
	// domains have all been removed from the account, which sends nothing.
	ChosenDomains DomainNames `json:"chosenDomains"`
	// Limits holds every limit that a send on the server is held to, each
	// with its use. On a live server they are the account's limit a minute,
	// its daily cap if it has one and its monthly cap, and the server's own
	// where Sendora set them. On a test server it is the cap that the
	// account's test servers share.
	Limits []ServerLimit `json:"limits"`
	// InboundCap is the account's monthly cap on received mail and its use,
	// or nil on a test server and for an account whose plan includes no
	// received mail.
	InboundCap *InboundCap `json:"inboundCap"`
	// SendingDomains holds the domains that a From address on the server may
	// use now: every verified sending domain of the account, or only the
	// chosen ones on a locked server. One in its 24 hours of warning has its
	// FailingSince set. On a test server, simulator.sendora.se comes last.
	// The account's key or the dashboard adds a sending domain.
	SendingDomains []SendableDomain `json:"sendingDomains"`
}

// ServerLimit is one limit that a send on the server is held to, and how
// much of it is used. A send counts one email for each recipient.
type ServerLimit struct {
	// Scope says whose limit it is.
	Scope LimitScope `json:"scope"`
	// Period says what the limit counts over.
	Period LimitPeriod `json:"period"`
	// Limit is how many emails the period allows.
	Limit int64 `json:"limit"`
	// Used is how many emails the period has taken so far.
	Used int64 `json:"used"`
	// ResetsAt is when the period ends and the count starts again, in UTC.
	ResetsAt time.Time `json:"resetsAt"`
}

// InboundCap is the account's monthly cap on received mail, apart from the
// limits on sending, and how much of it is used. Past the cap, mail to the
// account is refused for now, so that its senders try again.
type InboundCap struct {
	// Limit is how many emails the account may receive in its month, over
	// every inbound stream. A paying account's month runs from the day and
	// time of its first payment, and any other account's is the calendar
	// month in UTC. It is the account's monthly cap on sending until an
	// administrator moves it in the dashboard.
	Limit int64 `json:"limit"`
	// Used is how many emails the account has received this month, one for
	// each recipient.
	Used int64 `json:"used"`
	// ResetsAt is when the month ends and the count starts again, in UTC.
	ResetsAt time.Time `json:"resetsAt"`
}

// SendableDomain is a domain that a From address on the server may use now.
type SendableDomain struct {
	// Domain is the domain, the part of a From address after the @.
	Domain string `json:"domain"`
	// FailingSince is when a check first found one of the domain's records
	// missing or wrong, in UTC, or nil while every record is in place. Mail
	// keeps going out, and the first check 24 hours later that still misses
	// a record ends the domain's verification.
	FailingSince *time.Time `json:"failingSince"`
}

// Get returns the key's server: whether it is live or a test server, every
// limit that a send on it is held to with its use, the account's cap on
// received mail, and the domains that a From address on it may use.
func (resource ThisServerResource) Get(ctx context.Context, options ...CallOption) (*OwnServer, error) {
	request, err := call{operation: "Server.Get", method: http.MethodGet, route: "/v1/server",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[OwnServer](ctx, resource.calls(), request)
}

// Format prints the type alone under every verb.
func (resource ThisServerResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource ThisServerResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (ThisServerResource) shown() shown {
	return shown{typeName: "ThisServerResource"}
}

// Format prints the type, the server's id and the names of the other fields
// set, never their values, under every verb.
func (server OwnServer) Format(state fmt.State, verb rune) {
	server.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (server OwnServer) LogValue() slog.Value {
	return server.shown().logValue()
}

func (server OwnServer) shown() shown {
	return shown{typeName: "OwnServer", named: ids(valueOf("ServerID", server.ServerID)), fields: []field{
		fieldOf("Name", server.Name != ""),
		fieldOf("Mode", server.Mode != ""),
		fieldOf("CreatedAt", !server.CreatedAt.IsZero()),
		fieldOf("SendsFrom", server.SendsFrom != ""),
		fieldOf("ChosenDomains", server.ChosenDomains != DomainNames{}),
		fieldOf("Limits", server.Limits != nil),
		fieldOf("InboundCap", server.InboundCap != nil),
		fieldOf("SendingDomains", server.SendingDomains != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (limit ServerLimit) Format(state fmt.State, verb rune) {
	limit.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (limit ServerLimit) LogValue() slog.Value {
	return limit.shown().logValue()
}

func (limit ServerLimit) shown() shown {
	return shown{typeName: "ServerLimit", fields: []field{
		fieldOf("Scope", limit.Scope != ""),
		fieldOf("Period", limit.Period != ""),
		fieldOf("Limit", limit.Limit != 0),
		fieldOf("Used", limit.Used != 0),
		fieldOf("ResetsAt", !limit.ResetsAt.IsZero()),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (inboundCap InboundCap) Format(state fmt.State, verb rune) {
	inboundCap.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (inboundCap InboundCap) LogValue() slog.Value {
	return inboundCap.shown().logValue()
}

func (inboundCap InboundCap) shown() shown {
	return shown{typeName: "InboundCap", fields: []field{
		fieldOf("Limit", inboundCap.Limit != 0),
		fieldOf("Used", inboundCap.Used != 0),
		fieldOf("ResetsAt", !inboundCap.ResetsAt.IsZero()),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (domain SendableDomain) Format(state fmt.State, verb rune) {
	domain.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (domain SendableDomain) LogValue() slog.Value {
	return domain.shown().logValue()
}

func (domain SendableDomain) shown() shown {
	return shown{typeName: "SendableDomain", fields: []field{
		fieldOf("Domain", domain.Domain != ""),
		fieldOf("FailingSince", domain.FailingSince != nil),
	}}
}
