package sendoratest

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"net/http"
	"net/http/httptest"
	"strconv"
	"time"

	"sendora.se/go/sendora/internal/json"
)

// WebhookRequest returns a delivery of the body to the target, a path such
// as /webhooks/sendora, as Sendora posts one to a webhook, for a handler of
// net/http's to serve. It carries the headers that Sendora sends:
// Content-Type, User-Agent, Sendora-Event and Sendora-Delivery-Id, which
// name the body's event and id, and Sendora-Signature, signed with the
// secret at time.Now(). A body that is no event goes without the two that
// name it.
//
//	request := sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
//	recorder := httptest.NewRecorder()
//	handler.ServeHTTP(recorder, request)
//
// The request's context is context.Background(), as httptest.NewRequest
// gives one. WebhookRequest panics as httptest.NewRequest does for a target
// that it cannot read, and as [Sign] does without a secret.
func WebhookRequest(target string, body []byte, secret string) *http.Request {
	request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, target, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "Sendora-Webhooks/1")

	if event, id, isEvent := deliveryOf(body); isEvent {
		request.Header.Set("Sendora-Event", event)
		request.Header.Set("Sendora-Delivery-Id", id)
	}

	request.Header.Set("Sendora-Signature", Sign(body, secret, time.Now()))

	return request
}

// Sign returns the Sendora-Signature header of a body signed with the
// secret at the time, as Sendora signs a delivery, for a framework that is
// not net/http's. The verifier refuses a time more than its tolerance from
// now, so give the time of the code under test. Sign panics without a
// secret, which the verifier refuses too.
func Sign(body []byte, secret string, at time.Time) string {
	if secret == "" {
		panic("sendoratest: Sign needs the webhook's signing secret")
	}

	seconds := strconv.FormatInt(at.Unix(), 10)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(seconds + "."))
	mac.Write(body)

	return "t=" + seconds + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

// The body's event and its id, both strings, or false.
func deliveryOf(body []byte) (string, string, bool) {
	var fields map[string]jsontext.Value

	if json.Read(body, &fields) != nil {
		return "", "", false
	}

	event, isEvent := textOf(fields["event"])
	id, hasID := textOf(fields["id"])

	return event, id, isEvent && hasID
}

func textOf(value jsontext.Value) (string, bool) {
	var text string

	return text, value.Kind() == jsontext.KindString && json.Read(value, &text) == nil
}
