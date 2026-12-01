package sendora

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL        = "https://api.sendora.se"
	defaultHost           = "api.sendora.se"
	defaultAttemptTimeout = 30 * time.Second
	defaultMaxRetries     = 2
	highestPort           = 65535
	// The API's pattern for an idempotency key allows 255 characters.
	longestIdempotencyKey = 255
)

// Option sets how a client calls the API. Only this package makes one,
// through the functions whose names start with With.
type Option interface {
	applyTo(chosen *settings) error
}

// CallOption sets how one call goes. Only this package makes one, such as
// through [WithIdempotencyKey].
type CallOption interface {
	applyToCall(chosen *callSettings) error
}

type settings struct {
	// The base URL without its final slash, which each route's path follows,
	// and its host alone, which a failure's message names. Both are empty
	// until an option or the environment gives a base URL.
	baseURL, host string
	timeout       time.Duration
	maxRetries    int
	// A copy of a customer's client that follows no redirect, or nil for the
	// SDK's own.
	httpClient *http.Client
	// Nil for nowhere.
	logger *slog.Logger
}

type callSettings struct {
	idempotencyKey string
}

type option func(chosen *settings) error

type callOption func(chosen *callSettings) error

// WithBaseURL sets the base URL of the API, https://api.sendora.se unless an
// option or SENDORA_BASE_URL sets another. It must be https with a host, or
// http to localhost or a loopback address alone, so that the key never
// crosses a network in clear. A path is kept as a prefix of each route's.
//
// A user, a password, a query, a fragment and a port outside 1 to 65535
// are refused. So are LOCALHOST and localhost. for http, since Go's proxy
// rule compares the name as written and would send either through a
// proxy. The error names the option, never the URL, which can hold a
// password.
func WithBaseURL(baseURL string) Option {
	return option(func(chosen *settings) error {
		parsed, host, err := parseBaseURL(baseURL, "the URL of WithBaseURL")
		if err != nil {
			return err
		}

		chosen.baseURL, chosen.host = parsed, host

		return nil
	})
}

// WithAttemptTimeout bounds one attempt at a call, from its request to the
// last byte of its answer, 30 seconds unless set. The timeout must be
// positive.
//
// A call that the retries repeat takes an attempt's timeout each time, and
// the caller's context ends a call at once, whichever comes first.
func WithAttemptTimeout(timeout time.Duration) Option {
	return option(func(chosen *settings) error {
		if timeout <= 0 {
			return fmt.Errorf("%w: the timeout of WithAttemptTimeout must be positive", ErrInvalidArgument)
		}

		chosen.timeout = timeout

		return nil
	})
}

// WithMaxRetries sets how many times a call may go again after a failure
// that calling again could mend, 2 unless set, and 0 for never. The count
// must be 0 or more. The waits between the attempts of one call come to
// five seconds at most in all.
func WithMaxRetries(retries int) Option {
	return option(func(chosen *settings) error {
		if retries < 0 {
			return fmt.Errorf("%w: the count of WithMaxRetries must be 0 or more", ErrInvalidArgument)
		}

		chosen.maxRetries = retries

		return nil
	})
}

// WithHTTPClient sends every call through httpClient, for a proxy, a private
// certificate authority or a transport of the program's own. The SDK still
// builds each request with its own headers, and still applies its timeout
// and its retries. It calls through a copy that follows no redirect, which
// shares the client's transport and leaves the client as it was.
//
// The SDK's own transport speaks HTTP/1.1 alone, so that a timeout closes
// its connection and the next attempt opens a new one. Over HTTP/2, Go's
// default, a connection to a peer that has gone silent stays in use. A
// transport that retries by itself would repeat each attempt under the
// SDK's own retries.
func WithHTTPClient(httpClient *http.Client) Option {
	return option(func(chosen *settings) error {
		if httpClient == nil {
			return fmt.Errorf("%w: the client of WithHTTPClient is nil", ErrInvalidArgument)
		}

		chosen.httpClient = withoutRedirects(httpClient)

		return nil
	})
}

// WithLogger logs each retry to logger, at debug level, with the operation,
// the route's pattern, the attempt, the status, the code and the delay, and
// nothing of the request or its answer. Without one, the SDK logs nothing.
func WithLogger(logger *slog.Logger) Option {
	return option(func(chosen *settings) error {
		if logger == nil {
			return fmt.Errorf("%w: the logger of WithLogger is nil", ErrInvalidArgument)
		}

		chosen.logger = logger

		return nil
	})
}

// WithIdempotencyKey sends a send under the caller's own key, in place of
// the new one that the SDK makes for each send. The API carries out a send
// once per key, however often it comes, so the caller's own retry, after
// its context has ended a send, sends nothing twice.
//
// The key must be 1 to 255 printable ASCII characters, U+0020 to U+007E,
// with no space at either end. Only Email.Send, Email.SendBatch and
// Broadcasts.Send take one. Any other key, and a key that goes to any other
// call, fails the call before any request, with an error that wraps
// [ErrInvalidArgument] and never names the key.
func WithIdempotencyKey(key string) CallOption {
	return callOption(func(chosen *callSettings) error {
		if !printableKey(key) {
			return fmt.Errorf("%w: the key of WithIdempotencyKey must be 1 to 255 printable ASCII characters, "+
				"with no space at either end", ErrInvalidArgument)
		}

		chosen.idempotencyKey = key

		return nil
	})
}

func (set option) applyTo(chosen *settings) error {
	return set(chosen)
}

func (set callOption) applyToCall(chosen *callSettings) error {
	return set(chosen)
}

func defaults() settings {
	return settings{timeout: defaultAttemptTimeout, maxRetries: defaultMaxRetries}
}

func (chosen settings) with(options []Option) (settings, error) {
	for _, given := range options {
		if given == nil {
			return settings{}, fmt.Errorf("%w: options holds a nil Option", ErrInvalidArgument)
		}

		err := given.applyTo(&chosen)
		if err != nil {
			return settings{}, err
		}
	}

	return chosen, nil
}

// The base URL without its final slash, and its host alone. A message names
// the source, the option or the variable, in place of the URL.
func parseBaseURL(text, source string) (string, string, error) {
	parsed, err := url.Parse(text)
	if err != nil || parsed.Scheme != "https" && parsed.Scheme != "http" || parsed.Hostname() == "" {
		return "", "", notABaseURL(source)
	}

	err = refusedBaseURL(parsed, text, source)
	if err != nil {
		return "", "", err
	}

	origin := url.URL{Scheme: parsed.Scheme, Host: parsed.Host}
	base := origin.String() + strings.TrimRight(parsed.EscapedPath(), "/")

	// url.Parse takes a byte outside ASCII in an address's zone as written,
	// and refuses it once escaped.
	_, err = url.Parse(base)
	if err != nil {
		return "", "", notABaseURL(source)
	}

	return base, parsed.Hostname(), nil
}

func notABaseURL(source string) error {
	return fmt.Errorf("%w: %s must be an https URL with a host, such as %s", ErrInvalidArgument, source,
		defaultBaseURL)
}

func refusedBaseURL(parsed *url.URL, text, source string) error {
	if parsed.User != nil {
		return fmt.Errorf("%w: %s may not hold a user or a password", ErrInvalidArgument, source)
	}

	// url.Parse keeps no trace of an empty fragment but the text itself.
	if parsed.RawQuery != "" || parsed.ForceQuery || strings.Contains(text, "#") {
		return fmt.Errorf("%w: %s may not hold a query or a fragment", ErrInvalidArgument, source)
	}

	if !validPort(parsed) {
		return fmt.Errorf("%w: %s has a port outside 1 to %d", ErrInvalidArgument, source, highestPort)
	}

	if parsed.Scheme == "http" && !loopback(parsed.Hostname()) {
		return fmt.Errorf("%w: %s may use http only to localhost, in lower case and with no final dot, "+
			"or to a loopback address, so that the key never crosses a network in clear", ErrInvalidArgument, source)
	}

	return nil
}

// url.Parse takes a port of 0, of 65536 and of no digits after the colon.
func validPort(parsed *url.URL) bool {
	if parsed.Port() == "" && !strings.HasSuffix(parsed.Host, ":") {
		return true
	}

	port, err := strconv.ParseUint(parsed.Port(), 10, 16)

	return err == nil && port > 0
}

// Go's proxy rule sends localhost and a loopback address direct, and
// compares the name as written.
func loopback(host string) bool {
	address, err := netip.ParseAddr(host)
	if err != nil {
		return host == "localhost"
	}

	return address.IsLoopback()
}

func printableKey(key string) bool {
	return key != "" && len(key) <= longestIdempotencyKey && key[0] != ' ' && key[len(key)-1] != ' ' &&
		!strings.ContainsFunc(key, func(character rune) bool { return character < ' ' || character > '~' })
}
