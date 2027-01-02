package sendora

import (
	"bytes"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// ErrorFromResponse returns the *Error that a call returns for an answer
// with this status, header and body, for a test that stands in for the API.
// Of the header, it reads Retry-After alone. It never returns nil.
//
// A status from 200 to 399 is [ErrorCodeUnexpectedResponse] whatever the
// body, since a call reads a 2xx as its answer and follows no redirect. A
// status below 200 is [ErrorCodeConnectionFailed], with no status, as an
// answer that breaks HTTP. One from 600, which HTTP leaves undefined, is a
// server error. A body that holds no JSON object, such as the plain text of
// Sendora's edge, is [ErrorCodeRateLimited] with 429,
// [ErrorCodeRequestTooLarge] with 413, and [ErrorCodeUnexpectedResponse]
// with any other status.
func ErrorFromResponse(status int, header http.Header, body []byte) *Error {
	return refused(status, header.Get("Retry-After"), body)
}

func refused(status int, retryAfterHeader string, body []byte) *Error {
	found := details{retryAfterHeader: retryAfterHeader}
	answered := "The API answered " + strconv.Itoa(status)

	if status < http.StatusBadRequest {
		return carrying(noRefusal(status, answered), found)
	}

	fields, isObject := objectOf(body)
	if !isObject {
		return carrying(edgeRefusal(status, answered), found)
	}

	found.fields, found.json = fields, bytes.Clone(body)
	code := fields.code()

	return carrying(&Error{Code: code, StatusCode: status, Message: refusalMessage(code, fields, answered)}, found)
}

// A status below 400 refuses nothing, whatever the body says.
func noRefusal(status int, answered string) *Error {
	if status < http.StatusOK {
		return &Error{Code: ErrorCodeConnectionFailed, Message: answered + ", an interim status that cannot end a call."}
	}

	if status < http.StatusMultipleChoices {
		return &Error{
			Code:       ErrorCodeUnexpectedResponse,
			StatusCode: status,
			Message:    answered + ", a status that a refusal never has.",
		}
	}

	return &Error{
		Code:       ErrorCodeUnexpectedResponse,
		StatusCode: status,
		Message:    answered + ", a redirect, which the SDK never follows. Check the client's base URL.",
	}
}

// Traefik, at Sendora's edge, refuses a flood and an oversized body in
// plain text before the API sees either.
func edgeRefusal(status int, answered string) *Error {
	switch status {
	case http.StatusTooManyRequests:
		return &Error{
			Code:       ErrorCodeRateLimited,
			StatusCode: status,
			Message:    "Too many requests reached Sendora at once; its edge refused this one.",
		}
	case http.StatusRequestEntityTooLarge:
		return &Error{
			Code:       ErrorCodeRequestTooLarge,
			StatusCode: status,
			Message:    "The request body is larger than Sendora accepts; its edge refused it.",
		}
	default:
		return &Error{Code: ErrorCodeUnexpectedResponse, StatusCode: status, Message: answered + " without an error body."}
	}
}

func refusalMessage(code ErrorCode, fields refusalFields, answered string) string {
	if own, ok := ownMessage(code, fields); ok {
		return own
	}

	message, ok := fields.text("message")
	if !ok {
		return answered + " without an error message."
	}

	return message
}

// The API's messages for these two codes name keys of the customer's own,
// such as a metadata entry's, so for them the SDK writes its own.
func ownMessage(code ErrorCode, fields refusalFields) (string, bool) {
	if code == ErrorCodeInvalidRequest && fields.holdsList("issues") {
		return invalidRequest(fields.issues()), true
	}

	if code == ErrorCodeSubstitutionMissing {
		return missingSubstitutions(fields), true
	}

	return "", false
}

func invalidRequest(issues []ValidationIssue) string {
	if len(issues) == 0 {
		return "The request is invalid."
	}

	described := make([]string, 0, len(issues))

	for _, issue := range issues {
		if issue.Path == "" {
			described = append(described, issue.Message)
		} else {
			described = append(described, maskedPath(issue.Path)+": "+issue.Message)
		}
	}

	return "The request is invalid: " + strings.Join(described, "; ")
}

// A name of the customer's own follows metadata, headers or substitutions
// in a path, and runs to its end, dots and all.
func maskedPath(path string) string {
	segments := strings.Split(path, ".")
	for index, segment := range segments[:len(segments)-1] {
		if slices.Contains([]string{"metadata", "headers", "substitutions"}, segment) {
			return strings.Join(segments[:index+1], ".") + ".<key>"
		}
	}

	return path
}

func missingSubstitutions(fields refusalFields) string {
	message := "a message"
	if index, ok := fields.whole("index"); ok {
		message = "message " + strconv.FormatInt(index, 10)
	}

	named := "a substitution"
	if keys := fields.texts("keys"); len(keys) > 0 {
		named = strings.Join(slices.Repeat([]string{"{{ <key> }}"}, len(keys)), ", ") + howManyMore(fields, message)
	}

	return "The content names " + named + ", which " + message + " does not give."
}

// The API lists at most 100 keys, and only its message says how many more
// there are. The count stands between the last key and the message's end, so
// no key of the customer's passes for it.
func howManyMore(fields refusalFields, message string) string {
	says, _ := fields.text("message")
	named, cut := strings.CutSuffix(says, " more, which "+message+" does not give.")
	count := named[strings.LastIndexByte(named, ' ')+1:]

	if !cut || count == "" || strings.Trim(count, "0123456789,") != "" {
		return ""
	}

	return " and " + count + " more"
}
