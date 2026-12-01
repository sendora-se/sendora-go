package sendora

import (
	"context"
	"crypto/hmac"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"
)

const (
	// The largest delivery, which the API's limits give: a received message
	// whole, as JSON.
	largestDelivery = 20_971_520
	// How long Sendora waits for the answer to a delivery.
	answerWait = 10 * time.Second
)

// HandlerOption sets how a [WebhookHandler] receives deliveries. Only this
// package makes one, through [WithHandlerLogger], and each [VerifyOption],
// such as [WithTolerance], is a HandlerOption too.
type HandlerOption interface {
	applyToHandler(chosen *handlerSettings) error
}

// WebhookHandler is an [http.Handler] that receives the deliveries of a
// webhook, checks that each came from Sendora, and calls the program's
// function with its event, as [NewWebhookHandler] says. It is safe for use
// by many goroutines at once.
//
// Make one with [NewWebhookHandler]. A WebhookHandler that it did not make
// panics when it serves a request.
type WebhookHandler struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the secret.
	serve func(writer http.ResponseWriter, request *http.Request)
}

type handlerSettings struct {
	verify verifySettings
	// Nil for nowhere.
	logger *slog.Logger
}

type handlerOption func(chosen *handlerSettings) error

type receiver struct {
	secret   string
	handle   func(ctx context.Context, event Event) error
	settings handlerSettings
}

type refusal struct {
	status int
	code   ErrorCode
	// A body that did not come whole gets an empty answer, since its sender
	// may be gone.
	quiet bool
}

// NewWebhookHandler returns a handler for the deliveries of the webhook
// whose signing secret it is given. It calls handle with the event of each
// delivery that came from Sendora, and with the request's context:
//
//	handler, err := sendora.NewWebhookHandler(secret, handle)
//	if err != nil {
//		log.Fatal(err)
//	}
//	http.Handle("POST /webhooks/sendora", handler)
//
// Each request goes through these steps:
//
//  1. Before it reads the body, the handler answers 400 to a request whose
//     Sendora-Signature header is missing or malformed, or whose time is
//     further from now than the tolerance, five minutes unless
//     [WithTolerance] sets another.
//  2. It answers 413 at once to a request whose Content-Length is over
//     20 MiB, the largest delivery.
//  3. It reads the body within 10 seconds, the time that Sendora waits for
//     an answer. That deadline replaces the server's ReadTimeout, where the
//     server's writer allows a deadline. A body over 20 MiB gets 413, and the
//     rest of it is never read. A body that does not come whole gets 400
//     with an empty body.
//  4. It answers 400 to a body that no MAC of the header signs under the
//     secret, or that is signed but is no event.
//  5. It calls handle, and answers 204 when handle returns nil, and 500
//     when it returns an error, which Sendora retries.
//
// An answer of 400 or 413 holds its code alone, such as invalid_signature,
// unless the body did not come whole. The handler logs nothing of the body
// or of an error from handle, whose text is the program's. It leaves a panic
// in handle to the server, as any handler's is. [WithHandlerLogger] logs
// each refusal's code.
//
// A delivery can arrive more than once, and out of order, so key what handle
// does on the event's ID, and order by the event's own time. Sendora waits 10
// seconds for the answer, so hand slow work to a goroutine of the program's
// own, or to a queue.
//
// The http.Server that serves the handler should set ReadHeaderTimeout,
// ReadTimeout and IdleTimeout, since its zero value sets no limit at all.
//
// NewWebhookHandler fails with an error that wraps [ErrInvalidArgument] when
// the secret is empty, so that a program whose variable is unset stops at
// startup, when handle is nil, and when an option is nil or fails.
func NewWebhookHandler(secret string, handle func(ctx context.Context, event Event) error,
	options ...HandlerOption,
) (*WebhookHandler, error) {
	if secret == "" {
		return nil, fmt.Errorf("%w: NewWebhookHandler needs the webhook's signing secret", ErrInvalidArgument)
	}

	if handle == nil {
		return nil, fmt.Errorf("%w: the function of NewWebhookHandler is nil", ErrInvalidArgument)
	}

	chosen, err := handlerSettingsOf(options)
	if err != nil {
		return nil, err
	}

	served := receiver{secret: secret, handle: handle, settings: chosen}

	return &WebhookHandler{serve: served.serve}, nil
}

// WithHandlerLogger logs each refusal of a [WebhookHandler] to logger, at
// debug level, with its status and its code alone, so that a secret that no
// longer matches shows in the program's logs. The codes are:
//
//   - invalid_signature, stale_signature and unexpected_response for a 400
//     that the check of the delivery gave;
//   - request_too_large for a 413;
//   - timeout for a 400 to a body that did not come within the deadline, and
//     connection_failed for one to a body that broke off.
//
// The handler logs nothing else, an answer of 500 included. Without a
// logger, it logs nothing.
func WithHandlerLogger(logger *slog.Logger) HandlerOption {
	return handlerOption(func(chosen *handlerSettings) error {
		if logger == nil {
			return fmt.Errorf("%w: the logger of WithHandlerLogger is nil", ErrInvalidArgument)
		}

		chosen.logger = logger

		return nil
	})
}

// ServeHTTP receives one delivery, as [NewWebhookHandler] says.
func (handler WebhookHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	handler.serve(writer, request)
}

// Format prints the handler's type alone, never its secret, under every
// verb.
func (handler WebhookHandler) Format(state fmt.State, verb rune) {
	handler.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (handler WebhookHandler) LogValue() slog.Value {
	return handler.shown().logValue()
}

func (WebhookHandler) shown() shown {
	return shown{typeName: "WebhookHandler"}
}

func (set handlerOption) applyToHandler(chosen *handlerSettings) error {
	return set(chosen)
}

func handlerSettingsOf(options []HandlerOption) (handlerSettings, error) {
	chosen := handlerSettings{verify: verifySettings{toleranceSeconds: defaultToleranceSeconds}}

	for _, given := range options {
		if given == nil {
			return handlerSettings{}, fmt.Errorf("%w: options holds a nil HandlerOption", ErrInvalidArgument)
		}

		err := given.applyToHandler(&chosen)
		if err != nil {
			return handlerSettings{}, err
		}
	}

	return chosen, nil
}

func (served receiver) serve(writer http.ResponseWriter, request *http.Request) {
	event, refused := served.received(writer, request)
	if refused != nil {
		served.refuse(request.Context(), writer, *refused)

		return
	}

	status := http.StatusNoContent
	if served.handle(request.Context(), event) != nil {
		status = http.StatusInternalServerError
	}

	writer.WriteHeader(status)
}

func (served receiver) received(writer http.ResponseWriter, request *http.Request) (Event, *refusal) {
	header, failure := checkHeader(request.Header.Get("Sendora-Signature"), served.settings.verify.toleranceSeconds)
	if failure != nil {
		return nil, &refusal{status: http.StatusBadRequest, code: failure.Code}
	}

	if request.ContentLength > largestDelivery {
		return nil, tooLarge()
	}

	body, refused := readDelivery(writer, request)
	if refused != nil {
		return nil, refused
	}

	event, failure := header.verify(body, served.secret, hmac.Equal)
	if failure != nil {
		return nil, &refusal{status: http.StatusBadRequest, code: failure.Code}
	}

	return event, nil
}

func readDelivery(writer http.ResponseWriter, request *http.Request) ([]byte, *refusal) {
	// A writer that allows no deadline, such as httptest's recorder, fails
	// with http.ErrNotSupported, and the server's ReadTimeout bounds the read
	// instead. Any other failure leaves a connection that the read then finds
	// closed.
	_ = http.NewResponseController(writer).SetReadDeadline(time.Now().Add(answerWait))

	body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, largestDelivery))
	if err == nil {
		return body, nil
	}

	if _, over := errors.AsType[*http.MaxBytesError](err); over {
		return nil, tooLarge()
	}

	if errors.Is(err, os.ErrDeadlineExceeded) {
		return nil, &refusal{status: http.StatusBadRequest, code: ErrorCodeTimeout, quiet: true}
	}

	return nil, &refusal{status: http.StatusBadRequest, code: ErrorCodeConnectionFailed, quiet: true}
}

func tooLarge() *refusal {
	return &refusal{status: http.StatusRequestEntityTooLarge, code: ErrorCodeRequestTooLarge}
}

func (served receiver) refuse(ctx context.Context, writer http.ResponseWriter, refused refusal) {
	served.settings.logRefusal(ctx, refused)

	if refused.quiet {
		writer.WriteHeader(refused.status)

		return
	}

	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(refused.status)
	// The sender may be gone, and nothing is left to tell.
	_, _ = io.WriteString(writer, string(refused.code))
}

// A refusal's line holds its status and its code, which say nothing of the
// request.
func (chosen handlerSettings) logRefusal(ctx context.Context, refused refusal) {
	if chosen.logger == nil {
		return
	}

	chosen.logger.LogAttrs(ctx, slog.LevelDebug, "sendora: refused a webhook's request",
		slog.Int("status", refused.status),
		slog.String("code", string(refused.code)),
	)
}
