package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// ServerTokensResource creates, reads and revokes the keys of the account's
// servers. A key has full access to its server, or can only send. A server
// holds at most ten live keys, so each program can have its own. A rotation
// creates the new key, moves the program to it, and revokes the old one.
type ServerTokensResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateTokenRequest is a key to add to a server, as
// [ServerTokensResource.Create] takes it.
type CreateTokenRequest struct {
	// Name is the key's name, for people to tell the keys apart: 1 to 100
	// characters once the API strips the whitespace around them.
	Name string `json:"name"`
	// Access says what the key may do, everything inside its server unless
	// set, and never changes after. [TokenAccessSendOnly] makes a key that can
	// only send, which is enough for a system that sends over the API or SMTP.
	Access TokenAccess `json:"access,omitzero"`
}

// CreatedToken is a key just made, with its value, which the API shows this
// once. Nothing that the SDK prints or logs shows the value.
type CreatedToken struct {
	// TokenID is the key's id, which [ServerTokensResource.Get] and
	// [ServerTokensResource.Revoke] take.
	TokenID string `json:"tokenId"`
	// Name is the name given when the key was made, for people to tell the
	// keys apart.
	Name string `json:"name"`
	// Prefix is the key's first characters, to match the key with a value in
	// hand.
	Prefix string `json:"prefix"`
	// Access says whether the key does everything inside its server, or can
	// only send.
	Access TokenAccess `json:"access"`
	// CreatedAt is when the key was made, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// RevokedAt is when the key was revoked, in UTC, or nil while it works,
	// as a new key does.
	RevokedAt *time.Time `json:"revokedAt"`
	// Token is the key's value, which the API never shows again. Store it
	// where the program that sends reads it.
	Token string `json:"token"`
}

// Create makes another live key for a server, and returns its value, which
// the API never shows again. A server that holds ten live keys already
// fails with [ErrorCodeTokenLimit], whose [Error.Max] gives the cap, and an
// id that is no server of the account with [ErrorCodeNotFound].
//
// Create is never repeated after a failure that may have taken effect, since
// the first may have made the key. Look for it by its name with
// [ServerTokensResource.List] before trying again. Create fails with an
// error that wraps [ErrInvalidArgument], before any request, when serverID
// is empty, . or .., or not UTF-8, and when a string of the request is not
// UTF-8.
func (resource ServerTokensResource) Create(ctx context.Context, serverID string, request CreateTokenRequest,
	options ...CallOption,
) (*CreatedToken, error) {
	escaped, err := segment("serverID", serverID)
	if err != nil {
		return nil, err
	}

	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	created, err := call{operation: "Servers.Tokens.Create", method: http.MethodPost,
		route: "/v1/servers/{id}/tokens", ids: []string{escaped}, body: body}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[CreatedToken](ctx, resource.calls(), created)
}

// List returns every key of a server, revoked ones included. No key's value
// is part of the answer. An id that is no server of the account fails with
// [ErrorCodeNotFound].
//
// List fails with an error that wraps [ErrInvalidArgument], before any
// request, when serverID is empty, . or .., or not UTF-8.
func (resource ServerTokensResource) List(ctx context.Context, serverID string, options ...CallOption,
) (*TokenList, error) {
	escaped, err := segment("serverID", serverID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Servers.Tokens.List", method: http.MethodGet, route: "/v1/servers/{id}/tokens",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TokenList](ctx, resource.calls(), request)
}

// Get returns one key of a server, without its value. An id that is no
// server of the account, or no key of the server, fails with
// [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when serverID or tokenID is empty, . or .., or not UTF-8.
func (resource ServerTokensResource) Get(ctx context.Context, serverID, tokenID string, options ...CallOption,
) (*Token, error) {
	server, err := segment("serverID", serverID)
	if err != nil {
		return nil, err
	}

	token, err := segment("tokenID", tokenID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Servers.Tokens.Get", method: http.MethodGet,
		route: "/v1/servers/{id}/tokens/{tokenId}", ids: []string{server, token}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Token](ctx, resource.calls(), request)
}

// Revoke revokes a key of a server, which stops working at once. Revoking a
// key that is revoked already changes nothing. The server's only live key
// fails with [ErrorCodeLastToken], so that no server is locked out: create
// another first. An id that is no server of the account, or no key of the
// server, fails with [ErrorCodeNotFound].
//
// Revoke fails with an error that wraps [ErrInvalidArgument], before any
// request, when serverID or tokenID is empty, . or .., or not UTF-8.
func (resource ServerTokensResource) Revoke(ctx context.Context, serverID, tokenID string,
	options ...CallOption,
) error {
	server, err := segment("serverID", serverID)
	if err != nil {
		return err
	}

	token, err := segment("tokenID", tokenID)
	if err != nil {
		return err
	}

	revoked, err := call{operation: "Servers.Tokens.Revoke", method: http.MethodDelete,
		route: "/v1/servers/{id}/tokens/{tokenId}", ids: []string{server, token}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), revoked)
}

// Format prints the type alone under every verb.
func (resource ServerTokensResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource ServerTokensResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (ServerTokensResource) shown() shown {
	return shown{typeName: "ServerTokensResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request CreateTokenRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateTokenRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateTokenRequest) shown() shown {
	return shown{typeName: "CreateTokenRequest", fields: []field{
		fieldOf("Name", request.Name != ""),
		fieldOf("Access", request.Access != ""),
	}}
}

// Format prints the type, the key's id and the names of the other fields
// set, never their values, under every verb. So the key's value never
// shows.
func (created CreatedToken) Format(state fmt.State, verb rune) {
	created.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (created CreatedToken) LogValue() slog.Value {
	return created.shown().logValue()
}

func (created CreatedToken) shown() shown {
	return shown{typeName: "CreatedToken", named: ids(valueOf("TokenID", created.TokenID)), fields: []field{
		fieldOf("Name", created.Name != ""),
		fieldOf("Prefix", created.Prefix != ""),
		fieldOf("Access", created.Access != ""),
		fieldOf("CreatedAt", !created.CreatedAt.IsZero()),
		fieldOf("RevokedAt", created.RevokedAt != nil),
		fieldOf("Token", created.Token != ""),
	}}
}
