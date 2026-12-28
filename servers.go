package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const serverRoute = "/v1/servers/{id}"

// ServersResource creates, reads, updates and deletes the account's
// servers. Each server has keys, streams, a message log, suppressions and
// webhooks of its own, and is live or a test server for life.
type ServersResource struct {
	// Tokens creates, reads and revokes the keys of the account's servers.
	Tokens *ServerTokensResource

	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateServerRequest is a server to create, as [ServersResource.Create]
// takes it.
type CreateServerRequest struct {
	// Name is the server's name, which no other server of the account may
	// have: 1 to 100 characters once the API strips the whitespace around
	// them.
	Name string `json:"name"`
	// Mode says whether the server delivers, which stays so for its life:
	// [ServerModeLive] unless set. A test server's keys start sk_test_, and
	// its mail goes through everything but delivery, so it reaches nobody.
	Mode ServerMode `json:"mode,omitzero"`
	// SendsFrom says which of the account's domains the server sends from:
	// every verified one unless set. [SendsFromChosenDomains] locks it to
	// those that ChosenDomains names.
	SendsFrom SendsFrom `json:"sendsFrom,omitzero"`
	// ChosenDomains holds the domains that a locked server sends from: 1 to
	// 100 of the account's sending domains, verified or not. Set it with
	// [SendsFromChosenDomains], and only then.
	ChosenDomains DomainNames `json:"chosenDomains,omitzero"`
	// TokenAccess says what the server's first key may do, everything inside
	// the server unless set, and never changes after. [TokenAccessSendOnly]
	// makes a key that can only send.
	TokenAccess TokenAccess `json:"tokenAccess,omitzero"`
}

// UpdateServerRequest is a change to a server, as [ServersResource.Update]
// takes it: a new name, the domains that it sends from, or both. A field left
// unset keeps what the server has, and the API refuses a request that sets
// nothing.
type UpdateServerRequest struct {
	// Name is the new name, which no other server of the account may have: 1
	// to 100 characters once the API strips the whitespace around them.
	Name string `json:"name,omitzero"`
	// SendsFrom says which of the account's domains the server sends from.
	// [SendsFromChosenDomains] locks it to those that ChosenDomains names,
	// and [SendsFromAllDomains] opens it again.
	SendsFrom SendsFrom `json:"sendsFrom,omitzero"`
	// ChosenDomains holds the domains that a locked server sends from: 1 to
	// 100 of the account's sending domains, verified or not. They replace the
	// ones that it had. Set it with [SendsFromChosenDomains], and only then.
	ChosenDomains DomainNames `json:"chosenDomains,omitzero"`
}

// ServerList is every server of the account, as [ServersResource.List]
// returns it.
type ServerList struct {
	// Servers holds the account's servers, oldest first.
	Servers []Server `json:"servers"`
}

// Server is a server of the account.
type Server struct {
	// ServerID is the server's id, which the other calls of [ServersResource]
	// take.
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
}

// CreatedServer is a server just made, with its first key, whose value the
// API shows this once. Nothing that the SDK prints or logs shows the value.
type CreatedServer struct {
	// ServerID is the server's id, which the other calls of [ServersResource]
	// take.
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
	// Token is the server's first key, named default, with its value. Store
	// the value where the program that sends reads it, such as in
	// SENDORA_API_TOKEN.
	Token CreatedToken `json:"token"`
}

// Create makes a server with its default transactional stream and its first
// key, whose value the answer holds this once.
//
// A name that another server of the account has fails with
// [ErrorCodeServerExists], and a chosen domain that the account does not have
// with [ErrorCodeDomainNotFound]. An account that has as many servers as it
// may fails with [ErrorCodeServerLimit], whose [Error.Max] gives how many.
//
// Create is never repeated after a failure that may have taken effect, since
// the first may have made the server. Look for it by its name with
// [ServersResource.List] before trying again. Create fails with an error
// that wraps [ErrInvalidArgument], before any request, when a string of the
// request is not UTF-8.
func (resource ServersResource) Create(ctx context.Context, request CreateServerRequest, options ...CallOption,
) (*CreatedServer, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	created, err := call{operation: "Servers.Create", method: http.MethodPost, route: "/v1/servers", body: body}.
		under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[CreatedServer](ctx, resource.calls(), created)
}

// List returns every server of the account, oldest first.
func (resource ServersResource) List(ctx context.Context, options ...CallOption) (*ServerList, error) {
	request, err := call{operation: "Servers.List", method: http.MethodGet, route: "/v1/servers",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[ServerList](ctx, resource.calls(), request)
}

// Get returns one server of the account. An id that is no server of the
// account fails with [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when serverID is empty, . or .., or not UTF-8.
func (resource ServersResource) Get(ctx context.Context, serverID string, options ...CallOption) (*Server, error) {
	escaped, err := segment("serverID", serverID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Servers.Get", method: http.MethodGet, route: serverRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Server](ctx, resource.calls(), request)
}

// Update changes a server's name, the domains that it sends from, or both. If
// the API refuses one change, it makes neither. The server's id, its keys,
// its mode and all that it holds stay.
//
// A name that another server of the account has fails with
// [ErrorCodeServerExists], and a chosen domain that the account does not have
// with [ErrorCodeDomainNotFound]. Sendora's own server fails with
// [ErrorCodeServerReserved], and an id that is no server of the account with
// [ErrorCodeNotFound].
//
// Update fails with an error that wraps [ErrInvalidArgument], before any
// request, when serverID is empty, . or .., or not UTF-8, and when a string
// of the request is not UTF-8.
func (resource ServersResource) Update(ctx context.Context, serverID string, request UpdateServerRequest,
	options ...CallOption,
) (*Server, error) {
	escaped, err := segment("serverID", serverID)
	if err != nil {
		return nil, err
	}

	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	changed, err := call{operation: "Servers.Update", method: http.MethodPatch, route: serverRoute,
		ids: []string{escaped}, body: body, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Server](ctx, resource.calls(), changed)
}

// Delete removes a server with its keys, streams, messages, suppressions,
// list of addresses never tracked, and webhooks. What the server sent stays
// counted on the account's use. While the server's mail is still being
// delivered, Delete fails with [ErrorCodeServerInFlight], so try again once
// it has left. Sendora's own server fails with [ErrorCodeServerReserved].
// An id that is no server of the account fails with [ErrorCodeNotFound], as
// does a delete repeated after its answer was lost, since the first took
// effect.
//
// Delete fails with an error that wraps [ErrInvalidArgument], before any
// request, when serverID is empty, . or .., or not UTF-8.
func (resource ServersResource) Delete(ctx context.Context, serverID string, options ...CallOption) error {
	escaped, err := segment("serverID", serverID)
	if err != nil {
		return err
	}

	removed, err := call{operation: "Servers.Delete", method: http.MethodDelete, route: serverRoute,
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), removed)
}

// Format prints the type, and Tokens when it is set, under every verb.
func (resource ServersResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource ServersResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (resource ServersResource) shown() shown {
	return shown{typeName: "ServersResource", fields: []field{fieldOf("Tokens", resource.Tokens != nil)}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request CreateServerRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateServerRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateServerRequest) shown() shown {
	return shown{typeName: "CreateServerRequest", fields: []field{
		fieldOf("Name", request.Name != ""),
		fieldOf("Mode", request.Mode != ""),
		fieldOf("SendsFrom", request.SendsFrom != ""),
		fieldOf("ChosenDomains", request.ChosenDomains != DomainNames{}),
		fieldOf("TokenAccess", request.TokenAccess != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request UpdateServerRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request UpdateServerRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request UpdateServerRequest) shown() shown {
	return shown{typeName: "UpdateServerRequest", fields: []field{
		fieldOf("Name", request.Name != ""),
		fieldOf("SendsFrom", request.SendsFrom != ""),
		fieldOf("ChosenDomains", request.ChosenDomains != DomainNames{}),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (list ServerList) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list ServerList) LogValue() slog.Value {
	return list.shown().logValue()
}

func (list ServerList) shown() shown {
	return shown{typeName: "ServerList", fields: []field{fieldOf("Servers", list.Servers != nil)}}
}

// Format prints the type, the server's id and the names of the other fields
// set, never their values, under every verb.
func (server Server) Format(state fmt.State, verb rune) {
	server.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (server Server) LogValue() slog.Value {
	return server.shown().logValue()
}

func (server Server) shown() shown {
	return shown{typeName: "Server", named: ids(valueOf("ServerID", server.ServerID)), fields: []field{
		fieldOf("Name", server.Name != ""),
		fieldOf("Mode", server.Mode != ""),
		fieldOf("CreatedAt", !server.CreatedAt.IsZero()),
		fieldOf("SendsFrom", server.SendsFrom != ""),
		fieldOf("ChosenDomains", server.ChosenDomains != DomainNames{}),
	}}
}

// Format prints the type, the server's id and the names of the other fields
// set, never their values, under every verb. So the key's value never
// shows.
func (created CreatedServer) Format(state fmt.State, verb rune) {
	created.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (created CreatedServer) LogValue() slog.Value {
	return created.shown().logValue()
}

func (created CreatedServer) shown() shown {
	return shown{typeName: "CreatedServer", named: ids(valueOf("ServerID", created.ServerID)), fields: []field{
		fieldOf("Name", created.Name != ""),
		fieldOf("Mode", created.Mode != ""),
		fieldOf("CreatedAt", !created.CreatedAt.IsZero()),
		fieldOf("SendsFrom", created.SendsFrom != ""),
		fieldOf("ChosenDomains", created.ChosenDomains != DomainNames{}),
		fieldOf("Token", created.Token != CreatedToken{}),
	}}
}
