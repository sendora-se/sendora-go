package sendora

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidArgument is wrapped by each error that a mistake in the calling
// code causes, such as a missing or malformed key. Such an error comes
// before any request. Its message names the parameter or the variable at
// fault, and shows no value of yours.
var ErrInvalidArgument = errors.New("sendora: invalid argument")

// The longest wait in whole seconds that a time.Duration holds, about 292
// years.
const longestWait = math.MaxInt64 / int64(time.Second)

// Error is what a call returns when it fails once its request could start.
// Narrow an error to it with errors.As, or errors.AsType, and ask for a code
// with errors.Is:
//
//	if failure, ok := errors.AsType[*sendora.Error](err); ok && failure.Retryable() {
//		retryLater(failure)
//	}
//
// Its fields hold no customer data. What can hold some, such as the
// addresses that a suppression list refused, comes from its methods alone,
// each of which reports when the API gave none. A test builds one with
// [ErrorFromResponse], or as a literal such as
// &sendora.Error{Code: sendora.ErrorCodeNotFound}.
type Error struct {
	// Code says what went wrong.
	Code ErrorCode
	// StatusCode is the answer's HTTP status, or 0 when no answer came.
	StatusCode int
	// Message says what went wrong in words: the API's message, but for
	// ErrorCodeInvalidRequest with issues and for
	// ErrorCodeSubstitutionMissing, whose messages name keys of the
	// customer's own. For those two the SDK writes its own, which shows each
	// such key as <key>, and [Error.JSON] keeps the API's.
	Message string

	// A closure, which no printer that reads fields by reflection reaches.
	hidden func() details
}

type details struct {
	// The keys of the API's error, and the error as it came. Both are nil
	// when the answer held no JSON object.
	fields refusalFields
	json   []byte

	retryAfterHeader string
	idempotencyKey   string
	// Go's own error, for a failure that left an attempt without an answer,
	// or nil.
	cause error
	// Whether the request never left, as when its connection was refused,
	// so that even a call that is not idempotent may go again.
	unsent bool
	// Whether calling again would meet the same failure, as a certificate
	// that fails verification does.
	lasting bool
}

// Error returns the code, the status when an answer came, and the message,
// as in "sendora: not_found (404): No such id.". A failure that left a call
// without an answer adds Go's own error, which names the request's method
// and URL, as in "sendora: connection_failed: Could not connect to
// api.sendora.se: Post "https://api.sendora.se/v1/email": dial tcp ...".
func (failure *Error) Error() string {
	text := "sendora: " + string(failure.Code)
	if failure.StatusCode != 0 {
		text += " (" + strconv.Itoa(failure.StatusCode) + ")"
	}

	if failure.Message != "" {
		text += ": " + failure.Message
	}

	cause := failure.details().cause
	if cause != nil {
		text = strings.TrimSuffix(text, ".") + ": " + cause.Error()
	}

	return text
}

// Is reports whether target is the error's code, so that errors.Is finds a
// code in a chain of wrapped errors.
func (failure *Error) Is(target error) bool {
	code, ok := target.(ErrorCode)

	return ok && code == failure.Code
}

// Format prints what [Error.Error] returns under every verb, so that no
// verb prints a field that it hides.
func (failure *Error) Format(state fmt.State, verb rune) {
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb), failure.Error())
}

// LogValue logs the code, the status and the message as a group.
func (failure *Error) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("code", string(failure.Code)),
		slog.Int("status", failure.StatusCode),
		slog.String("message", failure.Message),
	)
}

// Retryable reports whether calling again could succeed: on a rate limit,
// on sending disabled for everyone, on a lost connection, on a timeout and
// on a failure on the API's side. A call has already retried within its
// budget. A refusal that the same call would meet again is never
// retryable, and neither is a certificate that fails verification or a
// port that speaks no TLS.
func (failure *Error) Retryable() bool {
	retryable := []ErrorCode{ErrorCodeRateLimited, ErrorCodeSendingDisabled, ErrorCodeConnectionFailed, ErrorCodeTimeout}

	return !failure.details().lasting &&
		(slices.Contains(retryable, failure.Code) || failure.StatusCode >= http.StatusInternalServerError)
}

// RetryAfter returns how long to wait before calling again: the answer's
// retryAfter, else its Retry-After header in whole seconds. A wait longer
// than a time.Duration holds is the longest one.
func (failure *Error) RetryAfter() (time.Duration, bool) {
	found := failure.details()

	seconds, ok := found.fields.whole("retryAfter")
	if !ok {
		seconds, ok = wholeNumber(found.retryAfterHeader)
	}

	if !ok {
		return 0, false
	}

	return waitOf(seconds), true
}

// A wait longer than a time.Duration holds is the longest one.
func waitOf(seconds int64) time.Duration {
	if seconds > longestWait {
		return time.Duration(math.MaxInt64)
	}

	return time.Duration(seconds) * time.Second
}

// Scope returns whose limit or cap refused the call, on
// [ErrorCodeRateLimited], [ErrorCodeDailyCapReached] and
// [ErrorCodeMonthlyCapReached].
func (failure *Error) Scope() (LimitScope, bool) {
	scope, ok := failure.details().fields.text("scope")

	return LimitScope(scope), ok
}

// Limit returns the emails a minute that the limit allows, on
// [ErrorCodeRateLimited].
func (failure *Error) Limit() (int64, bool) {
	return failure.details().fields.whole("limit")
}

// Cap returns the daily or the monthly cap, on [ErrorCodeDailyCapReached]
// and [ErrorCodeMonthlyCapReached].
func (failure *Error) Cap() (int64, bool) {
	return failure.details().fields.whole("cap")
}

// Used returns how much of the cap is used, on [ErrorCodeDailyCapReached]
// and [ErrorCodeMonthlyCapReached].
func (failure *Error) Used() (int64, bool) {
	return failure.details().fields.whole("used")
}

// ResetsAt returns when the day's or the month's count starts again, in
// UTC, on [ErrorCodeDailyCapReached] and [ErrorCodeMonthlyCapReached].
func (failure *Error) ResetsAt() (time.Time, bool) {
	return failure.details().fields.timeAt("resetsAt")
}

// Max returns how many may exist, on [ErrorCodeTokenLimit],
// [ErrorCodeSecretLimit], [ErrorCodeServerLimit], [ErrorCodeWebhookLimit]
// and [ErrorCodeUnverifiedDomainLimit].
func (failure *Error) Max() (int64, bool) {
	fields := failure.details().fields
	if most, ok := fields.whole("max"); ok {
		return most, true
	}

	return fields.whole("maxServers")
}

// StreamID returns the stream whose suppression list refused the
// recipients, on [ErrorCodeRecipientSuppressed] alone.
func (failure *Error) StreamID() (string, bool) {
	if failure.Code != ErrorCodeRecipientSuppressed {
		return "", false
	}

	return failure.details().fields.text("streamId")
}

// ExistingID returns the id of what already exists, on
// [ErrorCodeDomainExists], [ErrorCodeTrackingDomainExists],
// [ErrorCodeWebhookExists], [ErrorCodeStreamExists],
// [ErrorCodeInboundStreamExists] and [ErrorCodeInboundDomainExists] alone.
func (failure *Error) ExistingID() (string, bool) {
	key, named := existingIDKeys()[failure.Code]
	if !named {
		return "", false
	}

	return failure.details().fields.text(key)
}

// Index returns which of a broadcast's messages lacks a substitution, from
// 0, on [ErrorCodeSubstitutionMissing] alone.
func (failure *Error) Index() (int64, bool) {
	if failure.Code != ErrorCodeSubstitutionMissing {
		return 0, false
	}

	return failure.details().fields.whole("index")
}

// Keys returns the substitutions that a broadcast's message lacks, on
// [ErrorCodeSubstitutionMissing] alone. The message shows each as <key>.
func (failure *Error) Keys() []string {
	if failure.Code != ErrorCodeSubstitutionMissing {
		return nil
	}

	return failure.details().fields.texts("keys")
}

// Issues returns each field that failed validation, on
// [ErrorCodeInvalidRequest], in the API's order. A path can name a key of
// the customer's own, which the message shows as <key>.
func (failure *Error) Issues() []ValidationIssue {
	return failure.details().fields.issues()
}

// SuppressedRecipients returns the recipients that a suppression list
// refused, on [ErrorCodeRecipientSuppressed], whatever their reason, in the
// API's order.
func (failure *Error) SuppressedRecipients() []SuppressedRecipient {
	return failure.details().fields.suppressed()
}

// Addresses returns the simulator's addresses that a live server refused,
// on [ErrorCodeTestAddressOnLiveServer].
func (failure *Error) Addresses() []string {
	return failure.details().fields.texts("addresses")
}

// IdempotencyKey returns the key that a send went under: the caller's, or
// the one that the SDK made. The send repeated under it goes once, however
// often it is repeated. It is a method rather than a field, since an app
// may build its key from an address.
func (failure *Error) IdempotencyKey() (string, bool) {
	key := failure.details().idempotencyKey

	return key, key != ""
}

// JSON returns the API's error as it came, its own message and any key
// newer than this release included, or nil when the answer held no JSON
// object.
func (failure *Error) JSON() []byte {
	return bytes.Clone(failure.details().json)
}

// Unwrap returns Go's own error, on [ErrorCodeConnectionFailed] and
// [ErrorCodeTimeout] from a call that got no answer, so that errors.As finds
// a *tls.CertificateVerificationError, a *net.DNSError or a syscall.Errno in
// it. It returns nil when an answer came.
func (failure *Error) Unwrap() error {
	return failure.details().cause
}

// A literal leaves the closure nil.
func (failure *Error) details() details {
	if failure.hidden == nil {
		return details{}
	}

	return failure.hidden()
}

// A copy, so that the error that the key came with stays as it was.
func (failure *Error) sentUnder(key string) *Error {
	keyed := *failure
	found := failure.details()
	found.idempotencyKey = key

	return carrying(&keyed, found)
}

func carrying(failure *Error, found details) *Error {
	failure.hidden = func() details { return found }

	return failure
}

func existingIDKeys() map[ErrorCode]string {
	return map[ErrorCode]string{
		ErrorCodeDomainExists:         "domainId",
		ErrorCodeTrackingDomainExists: "trackingDomainId",
		ErrorCodeWebhookExists:        "webhookId",
		ErrorCodeStreamExists:         "streamId",
		ErrorCodeInboundStreamExists:  "streamId",
		ErrorCodeInboundDomainExists:  "inboundDomainId",
	}
}
