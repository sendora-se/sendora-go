package sendora

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	// Go runs a dial and a TLS handshake apart from the attempt that started
	// them, so an attempt's timeout leaves either running unless it has a
	// bound of its own.
	connectBound = 30 * time.Second
	// Go keeps 2 idle connections a host, which would make most calls of a
	// busy program open one. Each closes before Traefik's 180 idle seconds.
	mostIdleConnections = 100
	idleBound           = 90 * time.Second
	// Go would read 10 MB of an answer's headers.
	mostHeaderBytes = 64 << 10
	// A JSON answer may hold a received message's text, which JSON's escapes
	// grow by up to six bytes for one.
	answerCap = 256 << 20
	// The most that a received message may be.
	downloadCap = 36_700_160
	userAgent   = "sendora-go/" + Version
)

// Every client that the SDK makes shares one transport and its idle
// connections, unless given a customer's client. A transport for each
// would keep each one's connections and their goroutines alive.
//
//nolint:gochecknoglobals // the one transport, made on first use and never changed
var ownClient = sync.OnceValue(func() *http.Client {
	return &http.Client{Transport: newTransport(dialer().DialContext), CheckRedirect: refuseRedirects}
})

type transport struct {
	client *http.Client
	// The base URL without its final slash, and its host alone, which a
	// failure's message names.
	baseURL, host string
	key           func() string
	timeout       time.Duration
	// The most bytes of a JSON answer or an error, and of a download, which
	// a test lowers.
	answerCap, downloadCap int64
}

// The cause that an attempt's own timeout ends its context with. Its
// Timeout method lets os.IsTimeout and a net.Error's check see a timeout,
// while errors.Is never takes it for the caller's context.DeadlineExceeded.
type attemptTimeoutError struct {
	after time.Duration
}

func (timedOut *attemptTimeoutError) Error() string {
	return "the attempt's timeout of " + timedOut.after.String() + " passed"
}

func (*attemptTimeoutError) Timeout() bool {
	return true
}

func (*attemptTimeoutError) Temporary() bool {
	return true
}

func callerOf(key func() string, chosen settings) caller {
	return caller{
		attempt: transportOf(key, chosen).attempt, maxRetries: chosen.maxRetries, logger: chosen.logger,
		jitter: rand.Float64,
	}
}

func transportOf(key func() string, chosen settings) transport {
	client := chosen.httpClient
	if client == nil {
		client = ownClient()
	}

	return transport{
		client: client, baseURL: chosen.baseURL, host: chosen.host, key: key, timeout: chosen.timeout,
		answerCap: answerCap, downloadCap: downloadCap,
	}
}

// A test gives the transport an in-memory network's dial. A timeout closes
// a connection of HTTP/1.1, so the next attempt opens a new one. The API's
// JSON is small, so nothing is compressed, and the proxy comes from the
// environment, as Go's own transport takes it.
func newTransport(dial func(ctx context.Context, network, address string) (net.Conn, error)) *http.Transport {
	var protocols http.Protocols

	protocols.SetHTTP1(true)

	return &http.Transport{
		Proxy:                  http.ProxyFromEnvironment,
		DialContext:            dial,
		TLSHandshakeTimeout:    connectBound,
		DisableCompression:     true,
		MaxIdleConns:           mostIdleConnections,
		MaxIdleConnsPerHost:    mostIdleConnections,
		IdleConnTimeout:        idleBound,
		MaxResponseHeaderBytes: mostHeaderBytes,
		Protocols:              &protocols,
	}
}

func dialer() *net.Dialer {
	return &net.Dialer{Timeout: connectBound}
}

// Go would keep the key on a redirect to a subdomain, or to plain HTTP, so
// a 3xx reaches the SDK, which reads it as unexpected_response.
func refuseRedirects(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func withoutRedirects(customers *http.Client) *http.Client {
	copied := *customers
	copied.CheckRedirect = refuseRedirects

	return &copied
}

// The answer's body is read whole within the attempt's timeout.
func (sent transport) attempt(ctx context.Context, request call) (reply, *Error) {
	timedOut := &attemptTimeoutError{after: sent.timeout}

	ctx, cancel := context.WithTimeoutCause(ctx, sent.timeout, timedOut)
	defer cancel()

	// net/http sends an empty body as http.NoBody, which writes
	// Content-Length: 0 for a POST.
	outgoing, err := http.NewRequestWithContext(ctx, request.method, sent.url(request), bytes.NewReader(request.body))
	if err != nil {
		return reply{}, sent.failure(ctx, timedOut, err)
	}

	sent.setHeaders(outgoing.Header, request)

	response, err := sent.client.Do(outgoing)
	if err != nil {
		return reply{}, sent.failure(ctx, timedOut, err)
	}

	answer, failure := sent.read(ctx, timedOut, request, response)
	// The outcome is settled, so a failure to close changes nothing.
	_ = response.Body.Close()

	return answer, failure
}

func (sent transport) url(request call) string {
	target := sent.baseURL + request.path()
	if len(request.query) > 0 {
		target += "?" + request.query.Encode()
	}

	return target
}

func (sent transport) setHeaders(header http.Header, request call) {
	accept := "application/json"
	if request.download {
		accept = "*/*"
	}

	header.Set("Authorization", "Bearer "+sent.key())
	header.Set("Accept", accept)
	header.Set("User-Agent", userAgent)

	if request.body != nil {
		header.Set("Content-Type", "application/json")
	}

	if request.idempotencyKey != "" {
		header.Set("Idempotency-Key", request.idempotencyKey)
	}
}

// Go gives a 101 with Upgrade the raw connection as its body, which no
// timeout reaches, so a status below 200 is closed unread.
func (sent transport) read(ctx context.Context, timedOut error, request call, response *http.Response) (reply, *Error) {
	status := response.StatusCode
	if status < http.StatusOK {
		return reply{status: status}, nil
	}

	limit := sent.answerCap
	if request.download && status < http.StatusMultipleChoices {
		limit = sent.downloadCap
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return reply{}, sent.failure(ctx, timedOut, err)
	}

	if int64(len(body)) > limit {
		return reply{}, &Error{
			Code:       ErrorCodeUnexpectedResponse,
			StatusCode: status,
			Message: "The API answered " + strconv.Itoa(status) + " with more than " + strconv.FormatInt(limit, 10) +
				" bytes, which this release does not read.",
		}
	}

	return reply{status: status, retryAfter: response.Header.Get("Retry-After"), body: body}, nil
}

// When the caller's context ended the attempt, the caller returns the
// context's cause in place of this error.
func (sent transport) failure(ctx context.Context, timedOut, err error) *Error {
	found := details{cause: err, unsent: neverSent(err)}
	failure := &Error{Code: ErrorCodeConnectionFailed, Message: "The connection to " + sent.host + " failed."}

	switch {
	case errors.Is(context.Cause(ctx), timedOut):
		failure.Code = ErrorCodeTimeout
		failure.Message = "The API at " + sent.host + " did not answer within " + sent.timeout.String() + "."
	case timesOut(err):
		failure.Code = ErrorCodeTimeout
		failure.Message = "The connection to " + sent.host + " timed out."
	case errors.As(err, new(*tls.CertificateVerificationError)):
		found.lasting = true
		failure.Message = "The certificate of " + sent.host + " failed verification. Check the system's root " +
			"certificates or SSL_CERT_FILE, or trust a private authority through WithHTTPClient."
	case speaksNoTLS(err):
		found.lasting = true
		failure.Message = "The server at " + sent.host + " does not speak TLS on that port. Check the scheme and " +
			"the port of the base URL."
	case found.unsent:
		failure.Message = "Could not connect to " + sent.host + "."
	}

	return carrying(failure, found)
}

func timesOut(err error) bool {
	var timeout interface{ Timeout() bool }

	return errors.As(err, &timeout) && timeout.Timeout()
}

// net/http names a plain HTTP answer to a TLS handshake ErrSchemeMismatch,
// and crypto/tls any other answer that is no TLS a RecordHeaderError.
func speaksNoTLS(err error) bool {
	return errors.Is(err, http.ErrSchemeMismatch) || errors.As(err, new(tls.RecordHeaderError))
}

// A dial, its lookup and its timeout included, and a proxy's connection
// each fail before any byte of the request leaves.
func neverSent(err error) bool {
	var opening *net.OpError

	return errors.As(err, &opening) && (opening.Op == "dial" || opening.Op == "proxyconnect")
}
