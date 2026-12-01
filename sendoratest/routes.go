package sendoratest

import (
	"cmp"
	"io"
	"net/http"
	"slices"
	"strings"
)

const (
	sendRoute       = "POST /v1/email"
	batchRoute      = "POST /v1/email/batch"
	broadcastRoute  = "POST /v1/broadcasts"
	rawRoute        = "GET /v1/inbound/{id}/raw"
	attachmentRoute = "GET /v1/inbound/{id}/attachments/{attachmentId}"
	// The API's own answer, which its reference gives no example of.
	noSuchRoute = `{"error":"not_found","message":"No such route."}`
	// net/http sends a request again only when no byte of its answer came.
	halfAStatusLine = "HTTP/1.1 50"
	// The reference gives no example of a download, so a received message
	// is a short one of this package's own, and an attachment a few bytes.
	rawMessage = "From: Anna Andersson <anna@example.com>\r\n" +
		"To: support@example.se\r\n" +
		"Subject: A question about the invoice\r\n" +
		"Date: Tue, 15 Sep 2026 11:59:58 +0000\r\n" +
		"Message-ID: <20260915115958.a1b2@example.com>\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n" +
		"\r\n" +
		"Hi! I have a question about the invoice for September.\r\n"
	attachment = "%PDF-1.7\n%sendoratest\n"
)

type operationAnswer struct {
	// The method and the path's pattern, as the API reference names an
	// operation, such as GET /v1/messages/{id}.
	route  string
	status int
	// The JSON of the success, or "" for none.
	body string
}

type route struct {
	method string
	// The pattern's segments, each id's in braces.
	segments []string
	// A 0 for each literal segment and a 1 for each id, so that of two
	// routes that match one path the lesser shape has a literal where the
	// other first has an id.
	shape  string
	answer operationAnswer
}

func routesOf(answers []operationAnswer) []route {
	routes := make([]route, 0, len(answers))

	for _, answer := range answers {
		method, path, _ := strings.Cut(answer.route, " ")
		segments := strings.Split(path, "/")
		routes = append(routes, route{method: method, segments: segments, shape: shapeOf(segments), answer: answer})
	}

	return routes
}

func shapeOf(segments []string) string {
	var shape strings.Builder

	for _, segment := range segments {
		if isID(segment) {
			shape.WriteByte('1')
		} else {
			shape.WriteByte('0')
		}
	}

	return shape.String()
}

func (server *Server) serve(writer http.ResponseWriter, request *http.Request) {
	operation, found := server.routed(request)
	if !found {
		answer(writer, http.StatusNotFound, noSuchRoute)

		return
	}

	if next, failing := server.nextFailure(); failing {
		server.fail(writer, next)

		return
	}

	switch operation.route {
	case sendRoute:
		server.send(writer, request, operation.body)
	case batchRoute:
		server.sendBatch(writer, request, operation.body)
	case broadcastRoute:
		server.sendBroadcast(writer, request, operation.body)
	case rawRoute:
		download(writer, "message/rfc822", rawMessage)
	case attachmentRoute:
		download(writer, "application/octet-stream", attachment)
	default:
		answer(writer, operation.status, operation.body)
	}
}

// As the API's router takes one: of the routes that match, the one with a
// literal segment where the others have an id, the first such segment
// deciding.
func (server *Server) routed(request *http.Request) (operationAnswer, bool) {
	segments := strings.Split(request.URL.EscapedPath(), "/")
	matching := slices.DeleteFunc(slices.Clone(server.routes), func(candidate route) bool {
		return !candidate.matches(request.Method, segments)
	})

	if len(matching) == 0 {
		return operationAnswer{}, false
	}

	return slices.MinFunc(matching, func(first, second route) int {
		return cmp.Compare(first.shape, second.shape)
	}).answer, true
}

func (candidate route) matches(method string, segments []string) bool {
	if candidate.method != method || len(candidate.segments) != len(segments) {
		return false
	}

	for index, segment := range candidate.segments {
		if !isID(segment) && segment != segments[index] {
			return false
		}
	}

	return true
}

func isID(segment string) bool {
	return strings.HasPrefix(segment, "{")
}

func (server *Server) fail(writer http.ResponseWriter, next failure) {
	if !next.cut {
		answer(writer, next.status, next.body)

		return
	}

	connection, buffered, err := http.NewResponseController(writer).Hijack()
	if err != nil {
		server.tb.Errorf("sendoratest: FailNext could not cut the connection: %v", err)

		return
	}

	// The client learns of a broken connection from its call alone.
	_, _ = buffered.WriteString(halfAStatusLine)
	_ = buffered.Flush()
	_ = connection.Close()
}

func answer(writer http.ResponseWriter, status int, body string) {
	if body != "" {
		writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	}

	writer.WriteHeader(status)

	// A client that has gone learns of it from its call.
	_, _ = io.WriteString(writer, body)
}

func download(writer http.ResponseWriter, contentType, content string) {
	writer.Header().Set("Content-Type", contentType)

	_, _ = io.WriteString(writer, content)
}
