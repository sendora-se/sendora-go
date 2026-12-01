package sendoratest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sendora.se/go/sendora"
	"sendora.se/go/sendora/sendoratest"
)

// t stands in each example for the test's own *testing.T, which go test
// passes to a test function. No example runs, so it stays nil.
//
//nolint:gochecknoglobals // the test's own t, which an example function has none of
var t *testing.T

// The secret of the webhook that the handler under test verifies, which a
// test makes up.
const secret = "whsec_example"

func ExampleNewServer() {
	stub := sendoratest.NewServer(t)

	// The code under test sends through the stand-in's client.
	_, err := stub.Client().Email.Send(t.Context(), sendora.Email{
		From:    sendora.Address{Email: "orders@example.se"},
		To:      []sendora.Address{{Email: "anna@example.com"}},
		Subject: "Your order 1042",
		Text:    "Thank you for your order.",
	})
	if err != nil {
		t.Fatal(err)
	}

	if sent := stub.Sent(); len(sent) != 1 || sent[0].Emails[0].Subject != "Your order 1042" {
		t.Fatalf("sent %d messages", len(sent))
	}
}

func ExampleServer_Client() {
	stub := sendoratest.NewServer(t)

	// The retries are off unless the test turns them on, for code that
	// relies on them.
	client := stub.Client(sendora.WithMaxRetries(2))

	server, err := client.Server.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("the stand-in's server is named %s", server.Name)
}

func ExampleServer_AccountClient() {
	stub := sendoratest.NewServer(t)

	servers, err := stub.AccountClient().Servers.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("the stand-in's account has %d servers", len(servers.Servers))
}

func ExampleServer_Sent() {
	stub := sendoratest.NewServer(t)
	client := stub.Client()
	reset := sendora.Email{
		From:    sendora.Address{Email: "accounts@example.se"},
		To:      []sendora.Address{{Email: "erik@example.com"}},
		Subject: "Reset your password",
		Text:    "Follow the link to choose a new password.",
	}

	// The code under test sends twice under one key, as a retry of its own
	// does, and the server takes the send once.
	for range 2 {
		_, err := client.Email.Send(t.Context(), reset, sendora.WithIdempotencyKey("reset-erik-1"))
		if err != nil {
			t.Fatal(err)
		}
	}

	if sent := stub.Sent(); len(sent) != 1 || sent[0].IdempotencyKey != "reset-erik-1" {
		t.Fatalf("the server took %d sends", len(sent))
	}
}

func ExampleServer_FailNext() {
	stub := sendoratest.NewServer(t)
	stub.FailNext(sendora.ErrorCodeRecipientSuppressed)

	_, err := stub.Client().Email.Send(t.Context(), sendora.Email{
		From:    sendora.Address{Email: "invoices@example.se"},
		To:      []sendora.Address{{Email: "maria@example.com"}},
		Subject: "Your invoice for September",
		Text:    "The invoice is attached.",
	})

	// The reference's example of the error names a recipient that the
	// suppression list refused.
	failure, ok := errors.AsType[*sendora.Error](err)
	if !ok || failure.Code != sendora.ErrorCodeRecipientSuppressed || len(failure.SuppressedRecipients()) == 0 {
		t.Fatalf("the send gave %v", err)
	}
}

func ExampleServer_RefuseNext() {
	stub := sendoratest.NewServer(t)
	stub.RefuseNext(1, sendora.ErrorCodeRecipientSuppressed)

	reminder := sendora.Email{
		From:    sendora.Address{Email: "bookings@example.se"},
		Subject: "Your appointment tomorrow",
		Text:    "We look forward to seeing you.",
	}
	lena, omar := reminder, reminder
	lena.To = []sendora.Address{{Email: "lena@example.com"}}
	omar.To = []sendora.Address{{Email: "omar@example.com"}}

	result, err := stub.Client().Email.SendBatch(t.Context(), []sendora.Email{lena, omar})
	if err != nil {
		t.Fatal(err)
	}

	if _, refused := result.Results[1].(*sendora.RefusedBatchItem); !refused {
		t.Fatalf("the second email gave %v", result.Results[1])
	}
}

func ExampleEventJSON() {
	// The handler of the program under test.
	var bounced []string

	handler, err := sendora.NewWebhookHandler(secret, func(_ context.Context, event sendora.Event) error {
		if bounce, ok := event.(*sendora.BouncedEvent); ok && bounce.Details.Hard {
			bounced = append(bounced, bounce.Recipient)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	body := sendoratest.EventJSON(sendora.WebhookEventNameBounced, sendoratest.WithRecipient("anna@example.com"))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, sendoratest.WebhookRequest("/webhooks/sendora", body, secret))

	if recorder.Code != http.StatusNoContent || len(bounced) != 1 {
		t.Fatalf("the handler answered %d", recorder.Code)
	}
}

func ExampleWebhookRequest() {
	// A router of the program's own, whose handler verifies each delivery.
	router := http.NewServeMux()

	handler, err := sendora.NewWebhookHandler(secret, func(context.Context, sendora.Event) error { return nil })
	if err != nil {
		t.Fatal(err)
	}

	router.Handle("POST /webhooks/sendora", handler)

	request := sendoratest.WebhookRequest("/webhooks/sendora",
		sendoratest.EventJSON(sendora.WebhookEventNameDelivered), secret)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("the router answered %d", recorder.Code)
	}
}

func ExampleSign() {
	// A framework that is not net/http's hands its handler the raw body and
	// the header.
	body := sendoratest.EventJSON(sendora.WebhookEventNameDelivered)

	event, err := sendora.VerifyWebhook(body, sendoratest.Sign(body, secret, time.Now()), secret)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("verified the %s event", event.Info().Event)
}

func ExampleWithRecipient() {
	body := sendoratest.EventJSON(sendora.WebhookEventNameSpamComplaint,
		sendoratest.WithRecipient("johan@example.com"))

	_ = sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
}

func ExampleWithMessageID() {
	stub := sendoratest.NewServer(t)

	accepted, err := stub.Client().Email.Send(t.Context(), sendora.Email{
		From:    sendora.Address{Email: "receipts@example.se"},
		To:      []sendora.Address{{Email: "nils@example.com"}},
		Subject: "Your receipt",
		Text:    "Thank you for shopping with us.",
	})
	if err != nil {
		t.Fatal(err)
	}

	// The event about the message that the code under test sent.
	body := sendoratest.EventJSON(sendora.WebhookEventNameDelivered, sendoratest.WithMessageID(accepted.MessageID))

	_ = sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
}

func ExampleWithMetadata() {
	// The metadata that the code under test sends each order's email with.
	body := sendoratest.EventJSON(sendora.WebhookEventNameDelivered,
		sendoratest.WithMetadata(map[string]string{"order_id": "1042"}))

	_ = sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
}

func ExampleWithOccurredAt() {
	// Deliveries can arrive out of order, so the code under test keeps the
	// newer event about a message, which here arrives first.
	delivered := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	opened := sendoratest.EventJSON(sendora.WebhookEventNameOpened,
		sendoratest.WithOccurredAt(delivered.Add(time.Hour)))
	late := sendoratest.EventJSON(sendora.WebhookEventNameDelivered, sendoratest.WithOccurredAt(delivered))

	for _, body := range [][]byte{opened, late} {
		_ = sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
	}
}

func ExampleWithSoftBounce() {
	// A bounce that left the address off the suppression list, which the
	// code under test keeps sending to.
	body := sendoratest.EventJSON(sendora.WebhookEventNameBounced, sendoratest.WithSoftBounce())

	_ = sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
}

func ExampleWithoutContent() {
	// A webhook that takes received mail by reference, so the code under
	// test fetches the message itself.
	body := sendoratest.EventJSON(sendora.WebhookEventNameInbound, sendoratest.WithoutContent())

	_ = sendoratest.WebhookRequest("/webhooks/sendora", body, secret)
}
