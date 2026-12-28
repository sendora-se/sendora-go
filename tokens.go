package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// TokensResource reads the keys of the key's own server, with one that has
// full access. Only the account's key makes and revokes them, so that a
// stolen server key can make no other, and lock no one out.
type TokensResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// TokenList is every key of the server, as [TokensResource.List] returns it.
type TokenList struct {
	// Tokens holds the server's keys, revoked ones included.
	Tokens []Token `json:"tokens"`
}

// Token is a key of a server, without its value, which the API shows only
// once, when the key is made.
type Token struct {
	// TokenID is the key's id, which [TokensResource.Get] takes.
	TokenID string `json:"tokenId"`
	// Name is the name given when the key was made, for people to tell the
	// keys apart.
	Name string `json:"name"`
	// Prefix is the key's first characters, to match the key with a value in
	// hand.
	Prefix string `json:"prefix"`
	// Access says whether the key does everything inside its server, or can
	// only send. It never changes.
	Access TokenAccess `json:"access"`
	// CreatedAt is when the key was made, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// RevokedAt is when the key was revoked, in UTC, or nil while it works.
	RevokedAt *time.Time `json:"revokedAt"`
}

// List returns every key of the server, revoked ones included. No key's
// value is part of the answer.
func (resource TokensResource) List(ctx context.Context, options ...CallOption) (*TokenList, error) {
	request, err := call{operation: "Tokens.List", method: http.MethodGet, route: "/v1/tokens",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[TokenList](ctx, resource.calls(), request)
}

// Get returns one key of the server, without its value. An id that is no
// key of the server fails with [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when tokenID is empty, . or .., or not UTF-8.
func (resource TokensResource) Get(ctx context.Context, tokenID string, options ...CallOption) (*Token, error) {
	escaped, err := segment("tokenID", tokenID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Tokens.Get", method: http.MethodGet, route: "/v1/tokens/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Token](ctx, resource.calls(), request)
}

// Format prints the type alone under every verb.
func (resource TokensResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource TokensResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (TokensResource) shown() shown {
	return shown{typeName: "TokensResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (list TokenList) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list TokenList) LogValue() slog.Value {
	return list.shown().logValue()
}

func (list TokenList) shown() shown {
	return shown{typeName: "TokenList", fields: []field{fieldOf("Tokens", list.Tokens != nil)}}
}

// Format prints the type, the key's id and the names of the other fields
// set, never their values, under every verb.
func (token Token) Format(state fmt.State, verb rune) {
	token.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (token Token) LogValue() slog.Value {
	return token.shown().logValue()
}

func (token Token) shown() shown {
	return shown{typeName: "Token", named: ids(valueOf("TokenID", token.TokenID)), fields: []field{
		fieldOf("Name", token.Name != ""),
		fieldOf("Prefix", token.Prefix != ""),
		fieldOf("Access", token.Access != ""),
		fieldOf("CreatedAt", !token.CreatedAt.IsZero()),
		fieldOf("RevokedAt", token.RevokedAt != nil),
	}}
}
