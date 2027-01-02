package sendora

import (
	"encoding/json/jsontext"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"sendora.se/go/sendora/internal/json"
)

const (
	asciiDigits    = "0123456789"
	asciiLowercase = "abcdefghijklmnopqrstuvwxyz"
	// The API, in JavaScript, sends no whole number past 2^53 - 1 exactly,
	// which 54 bits hold with a sign, and none of more than 16 digits.
	wholeBits  = 54
	mostDigits = 16
)

// ValidationIssue is one field of a request that failed validation, from
// the issues of an [ErrorCodeInvalidRequest] refusal.
type ValidationIssue struct {
	// Path is where the field is in the request, its parts joined by dots,
	// such as to.0. It can name a key of the customer's own, such as a
	// metadata entry's, which the error's message shows as <key>.
	Path string `json:"path"`
	// Message says what is wrong with the field.
	Message string `json:"message"`
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (issue ValidationIssue) Format(state fmt.State, verb rune) {
	issue.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (issue ValidationIssue) LogValue() slog.Value {
	return issue.shown().logValue()
}

func (issue ValidationIssue) shown() shown {
	return shown{typeName: "ValidationIssue", fields: []field{
		fieldOf("Path", issue.Path != ""),
		fieldOf("Message", issue.Message != ""),
	}}
}

// SuppressedRecipient is a recipient that Sendora does not send to, since
// the address is on the stream's suppression list. An accepted message lists
// those that it leaves out. An [ErrorCodeRecipientSuppressed] refusal lists
// them all, since nobody was left to send to.
type SuppressedRecipient struct {
	// Address is the recipient's address.
	Address string `json:"address"`
	// Reason is why the address is on the list.
	Reason SuppressionReason `json:"reason"`
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (recipient SuppressedRecipient) Format(state fmt.State, verb rune) {
	recipient.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (recipient SuppressedRecipient) LogValue() slog.Value {
	return recipient.shown().logValue()
}

func (recipient SuppressedRecipient) shown() shown {
	return shown{typeName: "SuppressedRecipient", fields: []field{
		fieldOf("Address", recipient.Address != ""),
		fieldOf("Reason", recipient.Reason != ""),
	}}
}

// The keys of a refusal, each as it came, so that a key of the wrong type
// reads as absent rather than failing the error, as the other SDKs read
// one.
type refusalFields map[string]jsontext.Value

// The keys of the JSON object in body, or false when it holds none.
func objectOf(body []byte) (refusalFields, bool) {
	var fields refusalFields

	err := json.Read(body, &fields)

	// An empty object reads as no map, as null does.
	return fields, err == nil && jsontext.Value(body).Kind() == jsontext.KindBeginObject
}

// The API's code, or ErrorCodeUnexpectedResponse for one of another shape.
func (fields refusalFields) code() ErrorCode {
	code, _ := fields.text("error")
	if !apiShaped(code) {
		return ErrorCodeUnexpectedResponse
	}

	return ErrorCode(code)
}

func (fields refusalFields) text(key string) (string, bool) {
	return textOf(fields[key])
}

// A whole number from 0 to 2^53 - 1, as a JSON number or as a string of its
// digits, as the other SDKs read one.
func (fields refusalFields) whole(key string) (int64, bool) {
	if raw := fields[key]; raw.Kind() == jsontext.KindNumber {
		return wholeNumber(string(raw))
	}

	text, _ := fields.text(key)

	return wholeNumber(text)
}

// A time of the API's form, in UTC.
func (fields refusalFields) timeAt(key string) (time.Time, bool) {
	var read time.Time

	raw := fields[key]
	if raw.Kind() != jsontext.KindString || json.Read(raw, &read) != nil {
		return time.Time{}, false
	}

	return read, true
}

// The strings of a list. An entry of another type is left out, as the other
// SDKs leave it.
func (fields refusalFields) texts(key string) []string {
	var texts []string

	for _, entry := range fields.list(key) {
		if text, ok := textOf(entry); ok {
			texts = append(texts, text)
		}
	}

	return texts
}

// Each issue that has both its keys. Any other entry is left out.
func (fields refusalFields) issues() []ValidationIssue {
	var issues []ValidationIssue

	for _, entry := range fields.list("issues") {
		issue, _ := objectOf(entry)
		path, hasPath := issue.text("path")
		message, hasMessage := issue.text("message")

		if hasPath && hasMessage {
			issues = append(issues, ValidationIssue{Path: path, Message: message})
		}
	}

	return issues
}

// Each recipient that has both its keys, whatever its reason. Any other
// entry is left out.
func (fields refusalFields) suppressed() []SuppressedRecipient {
	var recipients []SuppressedRecipient

	for _, entry := range fields.list("suppressed") {
		recipient, _ := objectOf(entry)
		address, hasAddress := recipient.text("address")
		reason, hasReason := recipient.text("reason")

		if hasAddress && hasReason {
			recipients = append(recipients, SuppressedRecipient{Address: address, Reason: SuppressionReason(reason)})
		}
	}

	return recipients
}

// The entries of a list, or none when the key holds no list.
func (fields refusalFields) list(key string) []jsontext.Value {
	var entries []jsontext.Value

	err := json.Read(fields[key], &entries)
	// mutator-disable-next-line branch/if, equivalent: a failed read leaves entries nil
	if err != nil {
		return nil
	}

	return entries
}

func (fields refusalFields) holdsList(key string) bool {
	return fields[key].Kind() == jsontext.KindBeginArray
}

func textOf(raw jsontext.Value) (string, bool) {
	if raw.Kind() != jsontext.KindString {
		return "", false
	}

	var text string

	err := json.Read(raw, &text)

	return text, err == nil
}

// The number that 1 to 16 ASCII digits give, up to 2^53 - 1.
func wholeNumber(digits string) (int64, bool) {
	if len(digits) > mostDigits || strings.TrimLeft(digits, asciiDigits) != "" {
		return 0, false
	}

	number, err := strconv.ParseInt(digits, 10, wholeBits)
	if err != nil {
		return 0, false
	}

	return number, true
}

// The API's codes are snake_case. Anything else, such as the reason phrase
// that Fastify, the API's framework, answers with by itself, is no code.
func apiShaped(code string) bool {
	return code != "" && strings.Contains(asciiLowercase, code[:1]) &&
		strings.TrimLeft(code, asciiLowercase+asciiDigits+"_") == ""
}
