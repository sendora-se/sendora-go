package sendora

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"
)

// WebhooksResource registers the webhooks of the key's server, reads their
// deliveries and rolls their signing secrets. Sendora posts each of the
// server's events to a webhook's URL, signed with each of its live secrets,
// and posts it again with a growing wait until the endpoint takes it.
type WebhooksResource struct {
	// A closure, so that no printer that reads fields by reflection reaches
	// the key or the connections.
	calls func() caller
}

// CreateWebhookRequest is a webhook to register, as [WebhooksResource.Create]
// takes it. Only its URL is required.
type CreateWebhookRequest struct {
	// URL is where Sendora posts the events: https on a public host, without
	// credentials or a fragment, in at most 2048 characters.
	URL string `json:"url"`
	// Events names the events to post, and every event but opened and clicked
	// when it is nil. A list that is empty but not nil goes out as [], which
	// the API refuses.
	Events []WebhookEventName `json:"events,omitzero"`
	// StreamID limits the message events to one stream of the server, and
	// takes them from every stream when it is empty. The events of the caps
	// arrive either way.
	StreamID string `json:"streamId,omitzero"`
	// InboundContent says how the inbound event carries a received message,
	// and is [InboundContentFull] when it is empty.
	InboundContent InboundContent `json:"inboundContent,omitzero"`
}

// DeliveryQuery says which of a webhook's deliveries
// [WebhooksResource.ListDeliveries] reads, and which page of them. A query
// with nothing set is the first page of every delivery, of 100.
type DeliveryQuery struct {
	// Status reads only the deliveries in one state, such as those that
	// Sendora gave up on, and every delivery when it is empty.
	Status DeliveryStatus
	// Limit sets how many deliveries a page holds, from 1 to 1000, and 100
	// when it is 0.
	Limit int64
	// After starts after a page, from the page's Next.
	After string
}

// WebhookList is every webhook of the server, as [WebhooksResource.List]
// returns it.
type WebhookList struct {
	// Webhooks holds the server's webhooks, oldest first.
	Webhooks []Webhook `json:"webhooks"`
}

// Webhook is a webhook of the server: the URL that its events are posted
// to, the events that it takes and its live signing secrets, without their
// values.
type Webhook struct {
	// WebhookID is the webhook's id, which the other calls of
	// [WebhooksResource] take.
	WebhookID string `json:"webhookId"`
	// StreamID is the one stream whose message events the webhook takes, or
	// nil for every stream of the server. The events of the caps arrive
	// whatever the stream.
	StreamID *string `json:"streamId"`
	// URL is where the events are posted, as the API wrote it out when the
	// webhook was registered, such as with its host in lower case.
	URL string `json:"url"`
	// Events names the events that the webhook takes.
	Events []WebhookEventName `json:"events"`
	// Enabled reports whether the webhook takes events. Nothing is queued for
	// it while someone has switched it off in the dashboard.
	Enabled bool `json:"enabled"`
	// InboundContent says how the inbound event carries a received message.
	InboundContent InboundContent `json:"inboundContent"`
	// CreatedAt is when the webhook was registered, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// Secrets holds the live signing secrets, oldest first, without their
	// values. Every delivery is signed with each of them.
	Secrets []WebhookSecret `json:"secrets"`
}

// CreatedWebhook is a webhook just registered, with its signing secret,
// which the API shows this once. Nothing that the SDK prints or logs shows
// the secret.
type CreatedWebhook struct {
	// WebhookID is the webhook's id, which the other calls of
	// [WebhooksResource] take.
	WebhookID string `json:"webhookId"`
	// StreamID is the one stream whose message events the webhook takes, or
	// nil for every stream of the server. The events of the caps arrive
	// whatever the stream.
	StreamID *string `json:"streamId"`
	// URL is where the events are posted, as the API wrote it out, such as
	// with its host in lower case.
	URL string `json:"url"`
	// Events names the events that the webhook takes.
	Events []WebhookEventName `json:"events"`
	// Enabled reports whether the webhook takes events, which a new one does.
	Enabled bool `json:"enabled"`
	// InboundContent says how the inbound event carries a received message.
	InboundContent InboundContent `json:"inboundContent"`
	// CreatedAt is when the webhook was registered, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// Secrets holds the webhook's one live signing secret, without its value.
	Secrets []WebhookSecret `json:"secrets"`
	// Secret is the signing secret's value, which the API never shows again.
	// Store it where the receiver reads it, and verify each delivery with it.
	Secret string `json:"secret"`
}

// WebhookSecret is a live signing secret of a webhook, by its id and its
// age. Its value was shown once, when it was made.
type WebhookSecret struct {
	// SecretID is the secret's id, which [WebhooksResource.DeleteSecret]
	// takes.
	SecretID string `json:"secretId"`
	// CreatedAt is when the secret was made, in UTC.
	CreatedAt time.Time `json:"createdAt"`
}

// CreatedWebhookSecret is a webhook's second signing secret, just made, with
// its value, which the API shows this once. Nothing that the SDK prints or
// logs shows the value.
type CreatedWebhookSecret struct {
	// SecretID is the secret's id, which [WebhooksResource.DeleteSecret]
	// takes.
	SecretID string `json:"secretId"`
	// CreatedAt is when the secret was made, in UTC.
	CreatedAt time.Time `json:"createdAt"`
	// Secret is the secret's value, which the API never shows again. Store it
	// where the receiver reads its secrets.
	Secret string `json:"secret"`
}

// DeliveryPage is one page of a webhook's deliveries.
type DeliveryPage struct {
	// Deliveries holds the page's deliveries, newest first.
	Deliveries []Delivery `json:"deliveries"`
	// Next is what the next page's query takes as After, or nil on the last
	// page.
	Next *string `json:"next"`
}

// Delivery is one event on its way to a webhook, posted again with a
// growing wait until the endpoint takes it or Sendora gives up.
type Delivery struct {
	// DeliveryID is the delivery's id, which [WebhooksResource.Replay] takes.
	DeliveryID string `json:"deliveryId"`
	// MessageID is the sent message that the event is about, or nil for an
	// event about the caps and for an inbound event.
	MessageID *string `json:"messageId"`
	// InboundMessageID is the received message that an inbound event is
	// about, or nil for every other event.
	InboundMessageID *string `json:"inboundMessageId"`
	// Event names the event that the delivery carries.
	Event WebhookEventName `json:"event"`
	// Status says where the delivery stands.
	Status DeliveryStatus `json:"status"`
	// Attempts counts the delivery's attempts so far. A replay keeps the
	// count.
	Attempts int64 `json:"attempts"`
	// NextAttemptAt is when the next attempt is due, in UTC, or nil unless
	// the delivery is pending.
	NextAttemptAt *time.Time `json:"nextAttemptAt"`
	// LastStatusCode is the HTTP status that the endpoint gave the last
	// attempt, or nil when that attempt got no answer or none has run.
	LastStatusCode *int64 `json:"lastStatusCode"`
	// LastError says why the last attempt failed, as a code such as http_503
	// or timeout, or nil when it succeeded or none has run.
	LastError *string `json:"lastError"`
	// DeliveredAt is when the endpoint took the event, in UTC, or nil before
	// then.
	DeliveredAt *time.Time `json:"deliveredAt"`
	// CreatedAt is when the event was queued for the webhook, in UTC.
	CreatedAt time.Time `json:"createdAt"`
}

// Create registers a URL to receive the server's events, and returns the
// webhook with its signing secret, which the API never shows again. Store
// the secret at once, and verify every delivery with it.
//
// A URL that the server has a webhook for already fails with
// [ErrorCodeWebhookExists], whose [Error.ExistingID] gives that webhook, and
// a server with as many webhooks as it may with [ErrorCodeWebhookLimit]. A
// StreamID that names no stream of the server fails with
// [ErrorCodeStreamNotFound], and a URL that is not https on a public host
// with [ErrorCodeInvalidRequest].
//
// Create is never repeated after a failure that may have taken effect, since
// the first may have registered the webhook, whose secret only its answer
// holds. Look for the URL with [WebhooksResource.List] before trying again.
// Create fails with an error that wraps [ErrInvalidArgument], before any
// request, when a string of the request is not UTF-8.
func (resource WebhooksResource) Create(ctx context.Context, request CreateWebhookRequest, options ...CallOption,
) (*CreatedWebhook, error) {
	body, err := bodyOf(request)
	if err != nil {
		return nil, err
	}

	created, err := call{operation: "Webhooks.Create", method: http.MethodPost, route: "/v1/webhooks",
		body: body}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[CreatedWebhook](ctx, resource.calls(), created)
}

// List returns every webhook of the server, oldest first, without the values
// of their secrets.
func (resource WebhooksResource) List(ctx context.Context, options ...CallOption) (*WebhookList, error) {
	request, err := call{operation: "Webhooks.List", method: http.MethodGet, route: "/v1/webhooks",
		idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[WebhookList](ctx, resource.calls(), request)
}

// Get returns one webhook of the server, without the values of its secrets.
// An id that is no webhook of the server fails with [ErrorCodeNotFound].
//
// Get fails with an error that wraps [ErrInvalidArgument], before any
// request, when webhookID is empty, . or .., or not UTF-8.
func (resource WebhooksResource) Get(ctx context.Context, webhookID string, options ...CallOption,
) (*Webhook, error) {
	escaped, err := segment("webhookID", webhookID)
	if err != nil {
		return nil, err
	}

	request, err := call{operation: "Webhooks.Get", method: http.MethodGet, route: "/v1/webhooks/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Webhook](ctx, resource.calls(), request)
}

// Delete removes a webhook, and the deliveries still pending go with it. An
// id that is no webhook of the server fails with [ErrorCodeNotFound], as
// does a delete repeated after its answer was lost, since the first took
// effect.
//
// Delete fails with an error that wraps [ErrInvalidArgument], before any
// request, when webhookID is empty, . or .., or not UTF-8.
func (resource WebhooksResource) Delete(ctx context.Context, webhookID string, options ...CallOption) error {
	escaped, err := segment("webhookID", webhookID)
	if err != nil {
		return err
	}

	removed, err := call{operation: "Webhooks.Delete", method: http.MethodDelete, route: "/v1/webhooks/{id}",
		ids: []string{escaped}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), removed)
}

// ListDeliveries returns one page of the events handed to a webhook, newest
// first, each with its last attempt's outcome. Pass the page's Next as the
// next query's After, or range over [WebhooksResource.ListAllDeliveries]
// instead. An id that is no webhook of the server fails with
// [ErrorCodeNotFound].
//
// ListDeliveries fails with an error that wraps [ErrInvalidArgument], before
// any request, when webhookID is empty, . or .., or not UTF-8, and when a
// string of the query is not UTF-8.
func (resource WebhooksResource) ListDeliveries(ctx context.Context, webhookID string, query DeliveryQuery,
	options ...CallOption,
) (*DeliveryPage, error) {
	return deliveryPage(ctx, resource.calls(), "Webhooks.ListDeliveries", webhookID, query, options)
}

// ListAllDeliveries returns every delivery of a webhook that the query
// matches, newest first, starting after the query's After. It fetches a
// page only when the loop reaches it, and none after a break. A page that
// fails yields its error once, with no delivery, and ends the loop, as do
// an id and a query that fail before any request.
func (resource WebhooksResource) ListAllDeliveries(ctx context.Context, webhookID string, query DeliveryQuery,
	options ...CallOption,
) iter.Seq2[*Delivery, error] {
	calls := resource.calls()

	return pages(query.After, func(after string) (*DeliveryPage, error) {
		page := query
		page.After = after

		return deliveryPage(ctx, calls, "Webhooks.ListAllDeliveries", webhookID, page, options)
	}, func(page *DeliveryPage) ([]Delivery, *string) {
		return page.Deliveries, page.Next
	})
}

// Replay queues a delivery again, whatever its state, with the same payload,
// and returns it pending, its next attempt due at once. Its count of
// attempts carries on, so a delivery that had used every retry is dead
// again after one more failure. An id that is no webhook of the server, or
// no delivery of the webhook, fails with [ErrorCodeNotFound].
//
// Replay is never repeated after a failure that may have taken effect, since
// the endpoint would then take the event once more. It fails with an error
// that wraps [ErrInvalidArgument], before any request, when webhookID or
// deliveryID is empty, . or .., or not UTF-8.
func (resource WebhooksResource) Replay(ctx context.Context, webhookID, deliveryID string, options ...CallOption,
) (*Delivery, error) {
	webhook, err := segment("webhookID", webhookID)
	if err != nil {
		return nil, err
	}

	delivery, err := segment("deliveryID", deliveryID)
	if err != nil {
		return nil, err
	}

	replayed, err := call{operation: "Webhooks.Replay", method: http.MethodPost,
		route: "/v1/webhooks/{id}/deliveries/{deliveryId}/replay", ids: []string{webhook, delivery}}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[Delivery](ctx, resource.calls(), replayed)
}

// CreateSecret adds a second live secret to a webhook, and returns it with
// its value, which the API never shows again. Every delivery then carries a
// signature for each live secret, the newest first. Move the receiver to the
// new secret, then delete the old one with [WebhooksResource.DeleteSecret].
// A webhook that holds two live secrets fails with [ErrorCodeSecretLimit],
// and an id that is no webhook of the server with [ErrorCodeNotFound].
//
// CreateSecret is never repeated after a failure that may have taken
// effect, since the first may have made the secret, whose value only its
// answer holds. It fails with an error that wraps [ErrInvalidArgument],
// before any request, when webhookID is empty, . or .., or not UTF-8.
func (resource WebhooksResource) CreateSecret(ctx context.Context, webhookID string, options ...CallOption,
) (*CreatedWebhookSecret, error) {
	escaped, err := segment("webhookID", webhookID)
	if err != nil {
		return nil, err
	}

	created, err := call{operation: "Webhooks.CreateSecret", method: http.MethodPost,
		route: "/v1/webhooks/{id}/secrets", ids: []string{escaped}}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[CreatedWebhookSecret](ctx, resource.calls(), created)
}

// DeleteSecret deletes a secret of a webhook, so that no delivery from the
// next one on is signed with it. The webhook's last live secret fails with
// [ErrorCodeLastSecret], so that every delivery carries a signature. An id
// that is no webhook of the server, or no secret of the webhook, fails with
// [ErrorCodeNotFound], as does a delete repeated after its answer was lost.
//
// DeleteSecret fails with an error that wraps [ErrInvalidArgument], before
// any request, when webhookID or secretID is empty, . or .., or not UTF-8.
func (resource WebhooksResource) DeleteSecret(ctx context.Context, webhookID, secretID string,
	options ...CallOption,
) error {
	webhook, err := segment("webhookID", webhookID)
	if err != nil {
		return err
	}

	secret, err := segment("secretID", secretID)
	if err != nil {
		return err
	}

	removed, err := call{operation: "Webhooks.DeleteSecret", method: http.MethodDelete,
		route: "/v1/webhooks/{id}/secrets/{secretId}", ids: []string{webhook, secret}, idempotent: true}.under(options)
	if err != nil {
		return err
	}

	return nothingOf(ctx, resource.calls(), removed)
}

// Format prints the type alone under every verb.
func (resource WebhooksResource) Format(state fmt.State, verb rune) {
	resource.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (resource WebhooksResource) LogValue() slog.Value {
	return resource.shown().logValue()
}

func (WebhooksResource) shown() shown {
	return shown{typeName: "WebhooksResource"}
}

func deliveryPage(ctx context.Context, calls caller, operation, webhookID string, query DeliveryQuery,
	options []CallOption,
) (*DeliveryPage, error) {
	escaped, err := segment("webhookID", webhookID)
	if err != nil {
		return nil, err
	}

	values, err := query.values()
	if err != nil {
		return nil, err
	}

	request, err := call{operation: operation, method: http.MethodGet, route: "/v1/webhooks/{id}/deliveries",
		ids: []string{escaped}, query: values, idempotent: true}.under(options)
	if err != nil {
		return nil, err
	}

	return answerOf[DeliveryPage](ctx, calls, request)
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (request CreateWebhookRequest) Format(state fmt.State, verb rune) {
	request.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (request CreateWebhookRequest) LogValue() slog.Value {
	return request.shown().logValue()
}

func (request CreateWebhookRequest) shown() shown {
	return shown{typeName: "CreateWebhookRequest", fields: []field{
		fieldOf("URL", request.URL != ""),
		fieldOf("Events", request.Events != nil),
		fieldOf("StreamID", request.StreamID != ""),
		fieldOf("InboundContent", request.InboundContent != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (query DeliveryQuery) Format(state fmt.State, verb rune) {
	query.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (query DeliveryQuery) LogValue() slog.Value {
	return query.shown().logValue()
}

func (query DeliveryQuery) shown() shown {
	return shown{typeName: "DeliveryQuery", fields: []field{
		fieldOf("Status", query.Status != ""),
		fieldOf("Limit", query.Limit != 0),
		fieldOf("After", query.After != ""),
	}}
}

// The query as the API takes it, each field at its zero value left out. A
// status that is not UTF-8 fails it as an after does.
func (query DeliveryQuery) values() (url.Values, error) {
	if !utf8.ValidString(string(query.Status)) {
		return nil, fmt.Errorf("%w: the query's Status is not valid UTF-8", ErrInvalidArgument)
	}

	values, err := pageQuery(query.Limit, query.After)
	if err != nil {
		return nil, err
	}

	if query.Status != "" {
		values.Set("status", string(query.Status))
	}

	return values, nil
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (list WebhookList) Format(state fmt.State, verb rune) {
	list.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (list WebhookList) LogValue() slog.Value {
	return list.shown().logValue()
}

func (list WebhookList) shown() shown {
	return shown{typeName: "WebhookList", fields: []field{fieldOf("Webhooks", list.Webhooks != nil)}}
}

// Format prints the type, the ids of the webhook and its stream and the
// names of the other fields set, never their values, under every verb. The
// URL is the customer's own, and can hold a token of theirs.
func (webhook Webhook) Format(state fmt.State, verb rune) {
	webhook.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (webhook Webhook) LogValue() slog.Value {
	return webhook.shown().logValue()
}

func (webhook Webhook) shown() shown {
	return shown{
		typeName: "Webhook",
		named:    ids(valueOf("WebhookID", webhook.WebhookID), valueOf("StreamID", held(webhook.StreamID))),
		fields: []field{
			fieldOf("URL", webhook.URL != ""),
			fieldOf("Events", webhook.Events != nil),
			fieldOf("Enabled", webhook.Enabled),
			fieldOf("InboundContent", webhook.InboundContent != ""),
			fieldOf("CreatedAt", !webhook.CreatedAt.IsZero()),
			fieldOf("Secrets", webhook.Secrets != nil),
		},
	}
}

// Format prints the type, the ids of the webhook and its stream and the
// names of the other fields set, never their values, under every verb. So
// neither the URL nor the secret shows.
func (created CreatedWebhook) Format(state fmt.State, verb rune) {
	created.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (created CreatedWebhook) LogValue() slog.Value {
	return created.shown().logValue()
}

func (created CreatedWebhook) shown() shown {
	return shown{
		typeName: "CreatedWebhook",
		named:    ids(valueOf("WebhookID", created.WebhookID), valueOf("StreamID", held(created.StreamID))),
		fields: []field{
			fieldOf("URL", created.URL != ""),
			fieldOf("Events", created.Events != nil),
			fieldOf("Enabled", created.Enabled),
			fieldOf("InboundContent", created.InboundContent != ""),
			fieldOf("CreatedAt", !created.CreatedAt.IsZero()),
			fieldOf("Secrets", created.Secrets != nil),
			fieldOf("Secret", created.Secret != ""),
		},
	}
}

// Format prints the type, the secret's id and the names of the other fields
// set, never their values, under every verb.
func (secret WebhookSecret) Format(state fmt.State, verb rune) {
	secret.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (secret WebhookSecret) LogValue() slog.Value {
	return secret.shown().logValue()
}

func (secret WebhookSecret) shown() shown {
	return shown{typeName: "WebhookSecret", named: ids(valueOf("SecretID", secret.SecretID)), fields: []field{
		fieldOf("CreatedAt", !secret.CreatedAt.IsZero()),
	}}
}

// Format prints the type, the secret's id and the names of the other fields
// set, never their values, under every verb. So the secret's value never
// shows.
func (created CreatedWebhookSecret) Format(state fmt.State, verb rune) {
	created.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (created CreatedWebhookSecret) LogValue() slog.Value {
	return created.shown().logValue()
}

func (created CreatedWebhookSecret) shown() shown {
	return shown{typeName: "CreatedWebhookSecret", named: ids(valueOf("SecretID", created.SecretID)), fields: []field{
		fieldOf("CreatedAt", !created.CreatedAt.IsZero()),
		fieldOf("Secret", created.Secret != ""),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (page DeliveryPage) Format(state fmt.State, verb rune) {
	page.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (page DeliveryPage) LogValue() slog.Value {
	return page.shown().logValue()
}

func (page DeliveryPage) shown() shown {
	return shown{typeName: "DeliveryPage", fields: []field{
		fieldOf("Deliveries", page.Deliveries != nil),
		fieldOf("Next", page.Next != nil),
	}}
}

// Format prints the type, the ids of the delivery and of the message that it
// is about and the names of the other fields set, never their values, under
// every verb.
func (delivery Delivery) Format(state fmt.State, verb rune) {
	delivery.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (delivery Delivery) LogValue() slog.Value {
	return delivery.shown().logValue()
}

func (delivery Delivery) shown() shown {
	return shown{
		typeName: "Delivery",
		named: ids(valueOf("DeliveryID", delivery.DeliveryID), valueOf("MessageID", held(delivery.MessageID)),
			valueOf("InboundMessageID", held(delivery.InboundMessageID))),
		fields: []field{
			fieldOf("Event", delivery.Event != ""),
			fieldOf("Status", delivery.Status != ""),
			fieldOf("Attempts", delivery.Attempts != 0),
			fieldOf("NextAttemptAt", delivery.NextAttemptAt != nil),
			fieldOf("LastStatusCode", delivery.LastStatusCode != nil),
			fieldOf("LastError", delivery.LastError != nil),
			fieldOf("DeliveredAt", delivery.DeliveredAt != nil),
			fieldOf("CreatedAt", !delivery.CreatedAt.IsZero()),
		},
	}
}
