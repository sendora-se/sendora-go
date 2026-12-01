package sendora

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	defaultToleranceSeconds = 300
	// int64 holds every number of 18 digits, and one of 19 can pass it.
	mostSecondsDigits = 18
	// mutator-disable-next-line numbers/decrementer, equivalent: 63 bits hold every number of 18 digits too.
	secondsBits = 64
	// The 32 bytes of HMAC-SHA256, in hexadecimal.
	macDigits = 64
	// What ECMAScript's trim() strips, as the TypeScript SDK's verifier does.
	// strings.TrimSpace strips U+0085 too, and keeps U+FEFF.
	ecmaScriptWhitespace = "\t\n\v\f\r \U000000A0\U00001680\U00002000\U00002001\U00002002\U00002003\U00002004" +
		"\U00002005\U00002006\U00002007\U00002008\U00002009\U0000200A\U00002028\U00002029\U0000202F\U0000205F" +
		"\U00003000\U0000FEFF"
)

// VerifyOption sets how [VerifyWebhook] checks a delivery. Each is a
// [HandlerOption] too, which sets how a [WebhookHandler] checks one. Only
// this package makes one, through [WithTolerance].
type VerifyOption interface {
	HandlerOption

	applyToVerify(chosen *verifySettings) error
}

type verifySettings struct {
	toleranceSeconds int64
}

type verifyOption func(chosen *verifySettings) error

type signatureHeader struct {
	// Seconds since the epoch.
	timestamp int64
	// One for each live secret of the webhook.
	macs [][]byte
}

// VerifyWebhook checks that a delivery to a webhook came from Sendora, and
// returns its event. It takes the request's body exactly as it came,
// before anything parses it, its Sendora-Signature header, and the
// webhook's signing secret:
//
//	event, err := sendora.VerifyWebhook(body, request.Header.Get("Sendora-Signature"), secret)
//
// The header holds the time of sending and, for each live secret of the
// webhook, an HMAC-SHA256 of that time and the body. So a secret that is
// being rolled verifies as well as the one before it, and a captured
// delivery cannot be sent again once its time is more than the tolerance
// from now, five minutes unless [WithTolerance] sets another.
//
// A delivery that fails the check returns an [*Error]: of
// [ErrorCodeInvalidSignature] for a header that is missing, malformed or
// holds no MAC of the body under the secret, of [ErrorCodeStaleSignature]
// for a time too far from now, or of [ErrorCodeUnexpectedResponse] for a
// signed body that is no event. Answer each with 400. An empty secret, or
// an option that is nil or fails, gives an error that wraps
// [ErrInvalidArgument] instead, since an unset variable would otherwise
// fail every delivery unseen. Answer that with 500, which Sendora retries.
//
// The event is one of the package's event types, such as a
// *BouncedEvent, which a type switch tells apart. One that this release
// does not know, or whose body it cannot read, is an *UnknownEvent. A
// delivery can arrive more than once, so key what it does on the event's
// ID.
func VerifyWebhook(body []byte, signature, secret string, options ...VerifyOption) (Event, error) {
	return verifyWith(hmac.Equal, body, signature, secret, options)
}

// WithTolerance sets how far from now a delivery's time of sending may lie,
// either way, before [VerifyWebhook] or a [WebhookHandler] refuses it with
// [ErrorCodeStaleSignature]. It is five minutes unless set. The tolerance
// must be a positive whole number of seconds, since the time of sending
// counts whole seconds.
func WithTolerance(tolerance time.Duration) VerifyOption {
	return verifyOption(func(chosen *verifySettings) error {
		if tolerance < time.Second || tolerance%time.Second != 0 {
			return fmt.Errorf("%w: the tolerance of WithTolerance must be a positive whole number of seconds",
				ErrInvalidArgument)
		}

		chosen.toleranceSeconds = int64(tolerance / time.Second)

		return nil
	})
}

func (set verifyOption) applyToVerify(chosen *verifySettings) error {
	return set(chosen)
}

func (set verifyOption) applyToHandler(chosen *handlerSettings) error {
	return set(&chosen.verify)
}

// The comparison of two MACs is a seam, so that a test counts each.
func verifyWith(equal func(mac, expected []byte) bool, body []byte, signature, secret string,
	options []VerifyOption,
) (Event, error) {
	if secret == "" {
		return nil, fmt.Errorf("%w: VerifyWebhook needs the webhook's signing secret", ErrInvalidArgument)
	}

	chosen, err := verifySettingsOf(options)
	if err != nil {
		return nil, err
	}

	header, failure := checkHeader(signature, chosen.toleranceSeconds)
	if failure != nil {
		return nil, failure
	}

	event, failure := header.verify(body, secret, equal)
	if failure != nil {
		return nil, failure
	}

	return event, nil
}

// The handler makes these checks before it reads the body.
func checkHeader(signature string, toleranceSeconds int64) (signatureHeader, *Error) {
	header, failure := parseSignature(signature)
	if failure != nil {
		return signatureHeader{}, failure
	}

	failure = header.fresh(toleranceSeconds)
	if failure != nil {
		return signatureHeader{}, failure
	}

	return header, nil
}

func (header signatureHeader) verify(body []byte, secret string, equal func(mac, expected []byte) bool) (
	Event, *Error,
) {
	if !header.matches(expectedMAC(secret, header.timestamp, body), equal) {
		return nil, invalidSignature("No signature in the header matches the body under this secret.")
	}

	return eventOf(body)
}

func verifySettingsOf(options []VerifyOption) (verifySettings, error) {
	chosen := verifySettings{toleranceSeconds: defaultToleranceSeconds}

	for _, given := range options {
		if given == nil {
			return verifySettings{}, fmt.Errorf("%w: options holds a nil VerifyOption", ErrInvalidArgument)
		}

		err := given.applyToVerify(&chosen)
		if err != nil {
			return verifySettings{}, err
		}
	}

	return chosen, nil
}

// As the TypeScript SDK reads a header: the last t counts, each v1 must be
// a MAC, and every other part is skipped, one without = among them.
func parseSignature(header string) (signatureHeader, *Error) {
	if header == "" {
		return signatureHeader{}, invalidSignature("The request carries no Sendora-Signature header.")
	}

	stamp := ""

	var macs [][]byte

	for part := range strings.SplitSeq(header, ",") {
		name, value, hasValue := strings.Cut(part, "=")
		if !hasValue {
			continue
		}

		value = strings.Trim(value, ecmaScriptWhitespace)

		switch strings.Trim(name, ecmaScriptWhitespace) {
		case "t":
			stamp = value
		case "v1":
			mac, ok := macOf(value)
			if !ok {
				return signatureHeader{}, malformedSignature()
			}

			macs = append(macs, mac)
		}
	}

	timestamp, ok := secondsOf(stamp)
	if !ok || macs == nil {
		return signatureHeader{}, malformedSignature()
	}

	return signatureHeader{timestamp: timestamp, macs: macs}, nil
}

// 1 to 18 ASCII digits, since strconv.ParseInt takes a sign too. The
// number is meaningless unless the second result is true.
func secondsOf(digits string) (int64, bool) {
	seconds, err := strconv.ParseInt(digits, 10, secondsBits)

	return seconds, err == nil && len(digits) <= mostSecondsDigits && strings.TrimLeft(digits, asciiDigits) == ""
}

// 64 hexadecimal digits, of either case.
func macOf(digits string) ([]byte, bool) {
	if len(digits) != macDigits {
		return nil, false
	}

	mac, err := hex.DecodeString(digits)

	return mac, err == nil
}

// Unix drops the clock's fraction of a second, as the TypeScript SDK's
// Math.floor does.
func (header signatureHeader) fresh(toleranceSeconds int64) *Error {
	age := time.Now().Unix() - header.timestamp

	age = max(age, -age)
	if age <= toleranceSeconds {
		return nil
	}

	return &Error{Code: ErrorCodeStaleSignature, Message: "The signature's time is " + strconv.FormatInt(age, 10) +
		" seconds from now, more than the tolerance allows."}
}

// Every MAC is compared, without stopping at a match, so the time taken
// says nothing about which one matched.
func (header signatureHeader) matches(expected []byte, equal func(mac, expected []byte) bool) bool {
	matched := false
	for _, mac := range header.macs {
		matched = equal(mac, expected) || matched
	}

	return matched
}

// An HMAC made for each call, since a hash is not safe to share between
// goroutines. It signs the timestamp as parsed, so t=01789000000 signs
// 1789000000 and then a dot and the body.
func expectedMAC(secret string, timestamp int64, body []byte) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10) + "."))
	mac.Write(body)

	return mac.Sum(nil)
}

func invalidSignature(message string) *Error {
	return &Error{Code: ErrorCodeInvalidSignature, Message: message}
}

func malformedSignature() *Error {
	return invalidSignature("The Sendora-Signature header is malformed.")
}
