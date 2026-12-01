package sendoratest

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"sendora.se/go/sendora"
)

const (
	// The in-memory network answers any host, and no host under .test exists,
	// so a client taken off the network reaches nothing.
	baseURL = "https://api.sendora.test"
	// A test server's key, as sendora.IsTestKey reads one, and an account's.
	serverKey  = "sk_test_sendoratest"
	accountKey = "ak_sendoratest"
)

// Server is a stand-in Sendora for a test. It answers each operation of the
// API in memory, with the API reference's example of its success, and
// records each send. Make one with [NewServer].
//
// It answers as a test server does, with test true wherever an answer has
// it. A send's answer has a new message id and the time of the send, a
// batch's an accepted item for each email, and a broadcast's a new id and
// the number of its messages. A call that repeats an earlier one under its
// idempotency key gets the first answer again, or, with another body,
// sendora.ErrorCodeIdempotencyKeyMismatch, as the API answers. A delete
// answers 204, and a route that the API lacks the API's 404.
//
// A Server is safe for use by many goroutines at once. A failure fails the
// test that made it, so use it within that test, and give a subtest a
// Server of its own.
type Server struct {
	tb      testing.TB
	network *httptest.Server
	routes  []route

	mutex    sync.Mutex
	sent     []Send
	stored   map[storedKey]stored
	failures []failure
	// The body of the refusal of each email that the next batch refuses, by
	// its index.
	refusing map[int]string
}

// Send is a send, a batch or a broadcast that a [Server] took, as its
// client sent it.
type Send struct {
	// IdempotencyKey is the key that the call went under.
	IdempotencyKey string
	// Emails holds the email of a send, or each email of a batch in its
	// order, read back from the body. It is nil for a broadcast.
	Emails []sendora.Email
	// Broadcast is the broadcast read back from the body, or nil for a send
	// or a batch.
	Broadcast *sendora.SendBroadcastRequest
	// Body is the call's body as it came.
	Body []byte
}

type failure struct {
	// Whether the answer is half a status line and a closed connection, for
	// sendora.ErrorCodeConnectionFailed.
	cut    bool
	status int
	body   string
}

type refusal struct {
	status int
	// Whether the code can refuse one email of a batch.
	batch bool
	body  string
}

// NewServer starts a stand-in Sendora for the test, and closes it when the
// test ends. It serves on httptest's in-memory network, so it needs no port,
// and works inside a testing/synctest bubble too, where a server on
// loopback would stall the bubble's clock.
func NewServer(tb testing.TB) *Server {
	tb.Helper()

	server := &Server{
		tb: tb, routes: routesOf(operationAnswers()), stored: map[storedKey]stored{}, refusing: map[int]string{},
	}
	server.network = httptest.NewTestServer(tb, http.HandlerFunc(server.serve))
	// Once the server closes, net/http logs each connection that a client
	// dialed and never used as a failed TLS handshake.
	// mutator-disable-next-line numbers/decrementer, numbers/incrementer, equivalent: no flag shows in io.Discard
	server.network.Config.ErrorLog = log.New(io.Discard, "", 0)

	return server
}

// Client returns a client of the package sendora that calls the server
// with a test server's key. Its retries are off, so that [Server.FailNext]
// fails the call that it meets and no test waits on a backoff.
//
// The options apply after the server's own, so sendora.WithMaxRetries turns
// the retries on, and one such as sendora.WithBaseURL takes the client away
// from the server. A bad option fails the test.
func (server *Server) Client(options ...sendora.Option) *sendora.Client {
	server.tb.Helper()

	// A constructor that fails returns nil.
	client, err := sendora.NewClient(serverKey, server.options(options)...)
	if err != nil {
		server.tb.Fatalf("sendoratest: Client: %v", err)
	}

	return client
}

// AccountClient returns a client of the package sendora that calls the
// server with an account's key, as [Server.Client] does with a server's.
func (server *Server) AccountClient(options ...sendora.Option) *sendora.AccountClient {
	server.tb.Helper()

	client, err := sendora.NewAccountClient(accountKey, server.options(options)...)
	if err != nil {
		server.tb.Fatalf("sendoratest: AccountClient: %v", err)
	}

	return client
}

// Sent returns each send, batch and broadcast that the server took, in the
// order that it took them. A call that the server failed is not among them,
// and nor is one that repeated an earlier one under its idempotency key.
func (server *Server) Sent() []Send {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	return slices.Clone(server.sent)
}

// FailNext makes the server answer its next call with the API's error for
// the code, at its status, such as 422 for
// sendora.ErrorCodeRecipientSuppressed. The error's body is the API
// reference's example for the code where it has one, and otherwise the code
// and a message of this package's own. So the client returns its usual
// *sendora.Error, which holds the idempotency key of a send.
//
// For sendora.ErrorCodeConnectionFailed, the server writes half a status
// line and closes the connection, which net/http never sends again. Any
// other code of the SDK's own, or one that the API never returns, fails the
// test. Each call of FailNext fails one call, in turn.
func (server *Server) FailNext(code sendora.ErrorCode) {
	server.tb.Helper()

	next, known := failureOf(code)
	if !known {
		server.tb.Fatalf("sendoratest: FailNext takes a code that the API returns, or ErrorCodeConnectionFailed, "+
			"not %q", code)

		return
	}

	server.mutex.Lock()
	defer server.mutex.Unlock()

	server.failures = append(server.failures, next)
}

// RefuseNext makes the server refuse the email at the index, from 0, in its
// next batch, with an item built as [Server.FailNext] builds an error. The
// code must be one that refuses an email of a batch, such as
// sendora.ErrorCodeRecipientSuppressed, or the test fails. So does a batch
// that has no email at the index.
func (server *Server) RefuseNext(index int, code sendora.ErrorCode) {
	server.tb.Helper()

	refused := refusals()[code]
	if index < 0 || !refused.batch {
		server.tb.Fatalf("sendoratest: RefuseNext takes an index from 0 and a code that refuses an email of a "+
			"batch, not %d and %q", index, code)

		return
	}

	server.mutex.Lock()
	defer server.mutex.Unlock()

	server.refusing[index] = refused.body
}

func (server *Server) options(given []sendora.Option) []sendora.Option {
	return append([]sendora.Option{
		sendora.WithBaseURL(baseURL), sendora.WithHTTPClient(server.network.Client()), sendora.WithMaxRetries(0),
	}, given...)
}

func failureOf(code sendora.ErrorCode) (failure, bool) {
	if code == sendora.ErrorCodeConnectionFailed {
		return failure{cut: true}, true
	}

	refused, known := refusals()[code]

	return failure{status: refused.status, body: refused.body}, known
}

func (server *Server) nextFailure() (failure, bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	if len(server.failures) == 0 {
		return failure{}, false
	}

	next := server.failures[0]
	server.failures = server.failures[1:]

	return next, true
}
