package sendora

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// ErasuresResource erases a person's data from every server of the account,
// as a request under the right to erasure asks.
type ErasuresResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateErasureRequest is a person to erase, as [ErasuresResource.Create]
// takes it.
type CreateErasureRequest struct {
	// Address is the person's e-mail address.
	Address string `json:"address"`
	// AllowSender says whether an address that the account itself sends from
	// may be erased. When true, which new(true) sets, each message sent from
	// it loses its content, and nobody can bring that back. So never set it
	// in a program that erases people by itself. When false or nil, such an
	// address fails with [ErrorCodeAddressIsSender].
	AllowSender *bool `json:"allowSender,omitzero"`
}

// Erasure is a request to erase one person's data from every server of the
// account, and its outcome once it is done.
type Erasure struct {
	// ErasureID is the erasure's id, which [ErasuresResource.Get] takes.
	ErasureID string `json:"erasureId"`
	// Status says whether Sendora has erased the person yet.
	Status ErasureStatus `json:"status"`
	// CreatedAt is when the erasure was asked for, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// CompletedAt is when the erasure was done, in UTC, or nil while it is
	// pending.
	CompletedAt *time.Time `json:"completedAt"`
	// Pseudonym is what now stands where the address was written in the
	// message log, or nil while the erasure is pending.
	Pseudonym *string `json:"pseudonym"`
	// Messages is how many sent messages to or from the address had their
	// content deleted, or nil while the erasure is pending.
	Messages *int64 `json:"messages"`
	// ReceivedMessages is how many received messages from, naming or to the
	// address had their content deleted, or nil while the erasure is pending.
	ReceivedMessages *int64 `json:"receivedMessages"`
}

// Create asks Sendora to erase one person from every server of the account.
// The content of every message to or from the address, sent and received, is
// deleted, and the address becomes a pseudonym in the message log. The
// answer is the pending erasure, which Sendora carries out within a minute,
// and [ErasuresResource.Get] then gives its outcome. It blocks nothing: later
// mail to or from the address is sent and received as before. An address
// that is no e-mail address fails with [ErrorCodeInvalidRequest]. One that
// the account itself sends from fails with [ErrorCodeAddressIsSender], unless
// AllowSender is true.
//
// Erasing an address again erases nothing more, so a Create whose answer was
// lost is repeated, which may file a second erasure of the address. Create
// fails with an error that wraps [ErrInvalidArgument], before any request,
// when a string of the request is not UTF-8.
func (resource ErasuresResource) Create(ctx context.Context, request CreateErasureRequest, options ...CallOption,
) (*Erasure, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	filed, err := call{operation: "Erasures.Create", method: http.MethodPost, route: "/v1/erasures", body: body,
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Erasure](ctx, resource.calls(), filed)
}

// Get returns one erasure of the account, with its outcome once it is done.
// A done erasure can be read for 30 days. An id that is no erasure of the
// account fails with [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when erasureID is empty, . or .., or not UTF-8.
func (resource ErasuresResource) Get(ctx context.Context, erasureID string, options ...CallOption) (*Erasure, error) {
	escaped, err := segment("erasureID", erasureID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Erasures.Get", method: http.MethodGet, route: "/v1/erasures/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Erasure](ctx, resource.calls(), request)
}

// Format prints the type alone under every verb.
func (resource ErasuresResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource ErasuresResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (ErasuresResource) shown() shown {
	return shown{typeName: "ErasuresResource"}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb. So the address never shows.
func (request CreateErasureRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateErasureRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateErasureRequest) shown() shown {
	return shown{typeName: "CreateErasureRequest", fields: []field{
		fieldOf("Address", request.Address != ""),
		fieldOf("AllowSender", request.AllowSender != nil),
	}}
}

// Format prints the type, the erasure's id and the names of the other fields
// set, never their values, under every verb. So the pseudonym, which stands
// for the person, never shows.
func (erasure Erasure) Format(state fmt.State, verb rune) {
	erasure.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (erasure Erasure) LogValue() slog.Value {
	return erasure.shown().logValue()
}

func (erasure Erasure) shown() shown {
	return shown{typeName: "Erasure", named: ids(valueOf("ErasureID", erasure.ErasureID)), fields: []field{
		fieldOf("Status", erasure.Status != ""),
		fieldOf("CreatedAt", !erasure.CreatedAt.IsZero()),
		fieldOf("CompletedAt", erasure.CompletedAt != nil),
		fieldOf("Pseudonym", erasure.Pseudonym != nil),
		fieldOf("Messages", erasure.Messages != nil),
		fieldOf("ReceivedMessages", erasure.ReceivedMessages != nil),
	}}
}
