package sendora

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
	"uuid"

	"sendora.se/go/sendora/internal/json"
)

type call struct {
	// The operation as a customer calls it, such as Email.Send, and its
	// route's pattern, such as /v1/messages/{id}, which a log line names in
	// place of the path.
	operation, route string
	// One for each {...} of the route, in its order, each escaped already.
	ids    []string
	method string
	query  url.Values
	// The request's JSON, or nil for none.
	body []byte
	// Whether the call goes under an idempotency key, as the three sends do.
	keyed bool
	// Empty for a call that sends none.
	idempotencyKey string
	// Whether sending the call again can do nothing twice: a read, an
	// update, a delete, an archive, or a send under its idempotency key.
	idempotent bool
	// Whether the answer is a file, which may be larger than JSON's cap.
	download bool
}

type reply struct {
	status int
	// The first Retry-After header's value, or empty for none.
	retryAfter string
	body       []byte
}

// A send goes under the caller's key, or a new one made once for the call,
// so that each retry repeats it, and the key makes it idempotent. Any other
// call refuses a key.
func (request call) under(options []CallOption) (call, error) {
	var chosen callSettings

	for _, given := range options {
		if given == nil {
			return call{}, fmt.Errorf("%w: options holds a nil CallOption", ErrInvalidArgument)
		}

		err := given.applyToCall(&chosen)
		if err != nil {
			return call{}, err
		}
	}

	if !request.keyed && chosen.idempotencyKey != "" {
		return call{}, fmt.Errorf("%w: WithIdempotencyKey is for Email.Send, Email.SendBatch and Broadcasts.Send "+
			"alone, not %s", ErrInvalidArgument, request.operation)
	}

	if request.keyed {
		request.idempotencyKey = chosen.idempotencyKey
		if request.idempotencyKey == "" {
			request.idempotencyKey = uuid.NewV4().String()
		}

		request.idempotent = true
	}

	return request, nil
}

func (request call) path() string {
	segments := strings.Split(request.route, "/")
	next := 0

	for index, part := range segments {
		if strings.HasPrefix(part, "{") {
			segments[index] = request.ids[next]
			next++
		}
	}

	return strings.Join(segments, "/")
}

// The error wraps ErrInvalidArgument and names the parameter, never the
// id. An id that is empty, . or .. would send the call to another route,
// and one that is not UTF-8 is no id of the API's.
func segment(parameter, value string) (string, error) {
	if value == "" || value == "." || value == ".." {
		return "", fmt.Errorf("%w: %s is empty, . or .., which would send the call to another route",
			ErrInvalidArgument, parameter)
	}

	if !utf8.ValidString(value) {
		return "", fmt.Errorf("%w: %s is not valid UTF-8", ErrInvalidArgument, parameter)
	}

	return url.PathEscape(value), nil
}

// A string that is not UTF-8 fails the request with an error that wraps
// ErrInvalidArgument and names the string's path, never its value.
func bodyOf(request any) ([]byte, error) {
	body, err := json.Write(request)
	if err != nil {
		return nil, fmt.Errorf("%w: the request cannot be sent as JSON: %w", ErrInvalidArgument, err)
	}

	return body, nil
}

// An answer of 2xx that this release cannot read never repeats the call,
// which took effect.
func answerOf[T any](ctx context.Context, calls caller, request call) (*T, error) {
	answered, err := calls.perform(ctx, request)
	if err != nil {
		return nil, err
	}

	var answer T

	err = json.Read(answered.body, &answer)
	if err != nil {
		return nil, unreadable(answered.status, err).sentUnder(request.idempotencyKey)
	}

	return &answer, nil
}

// An empty 200 gives an empty slice, and a 204, which brings no file, is
// unexpected_response.
func bytesOf(ctx context.Context, calls caller, request call) ([]byte, error) {
	answered, err := calls.perform(ctx, request)
	if err != nil {
		return nil, err
	}

	if answered.status == http.StatusNoContent {
		return nil, &Error{
			Code:       ErrorCodeUnexpectedResponse,
			StatusCode: answered.status,
			Message:    "The API answered 204, which brings no file.",
		}
	}

	return answered.body, nil
}

// A call that the API answers with 204 takes any status of 2xx as done and
// ignores its body, so that a body which the API adds later changes nothing.
func nothingOf(ctx context.Context, calls caller, request call) error {
	_, err := calls.perform(ctx, request)

	return err
}

// The problem names where it is in the answer and the type expected, never
// a value, and the error keeps no body, which can hold a received message
// whole.
func unreadable(status int, problem error) *Error {
	return &Error{
		Code:       ErrorCodeUnexpectedResponse,
		StatusCode: status,
		Message:    "The API answered " + strconv.Itoa(status) + ", which this release cannot read: " + problem.Error() + ".",
	}
}
