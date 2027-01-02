package sendora_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"sendora.se/go/sendora"
)

func ExampleNewClient() {
	// A key from a secret store of the program's own.
	client, err := sendora.NewClient(os.Getenv("MY_APP_SENDORA_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}

func ExampleNewClientFromEnv() {
	// The key comes from SENDORA_API_TOKEN, and the base URL from
	// SENDORA_BASE_URL when it is set.
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}

func ExampleClient_With() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// A job that must not wait on retries, with the client's key and
	// connections.
	once, err := client.With(sendora.WithMaxRetries(0))
	if err != nil {
		log.Fatal(err)
	}

	_ = once
}

func ExampleNewAccountClient() {
	// The account's key, from a secret store of the program's own.
	account, err := sendora.NewAccountClient(os.Getenv("MY_APP_SENDORA_ACCOUNT_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	_ = account
}

func ExampleNewAccountClientFromEnv() {
	// The key comes from SENDORA_ACCOUNT_TOKEN, and the base URL from
	// SENDORA_BASE_URL when it is set.
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	_ = account
}

func ExampleAccountClient_With() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// A setup script that waits longer for each answer, with the client's
	// key and connections.
	patient, err := account.With(sendora.WithAttemptTimeout(time.Minute))
	if err != nil {
		log.Fatal(err)
	}

	_ = patient
}

func ExampleIsTestKey() {
	// A program in production refuses a test server's key when it starts,
	// since that server delivers nothing.
	if os.Getenv("APP_ENV") == "production" && sendora.IsTestKey(os.Getenv("SENDORA_API_TOKEN")) {
		log.Fatal("SENDORA_API_TOKEN is a test server's key, which delivers nothing.")
	}
}

func ExampleWithBaseURL() {
	// A stand-in for the API on this machine, as in a test.
	client, err := sendora.NewClientFromEnv(sendora.WithBaseURL("http://127.0.0.1:3000"))
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}

func ExampleWithAttemptTimeout() {
	client, err := sendora.NewClientFromEnv(sendora.WithAttemptTimeout(10 * time.Second))
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}

func ExampleWithMaxRetries() {
	client, err := sendora.NewClientFromEnv(sendora.WithMaxRetries(5))
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}

func ExampleWithHTTPClient() {
	// A client that trusts a private authority, and speaks HTTP/1.1 alone,
	// as the SDK's own does.
	authority, err := os.ReadFile("/etc/ssl/private-authority.pem")
	if err != nil {
		log.Fatal(err)
	}

	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(authority)

	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)

	httpClient := &http.Client{Transport: &http.Transport{
		Proxy:           http.ProxyFromEnvironment,
		TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12},
		Protocols:       protocols,
	}}

	client, err := sendora.NewClientFromEnv(sendora.WithHTTPClient(httpClient))
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}

func ExampleWithLogger() {
	// Each retry, at debug level, with no data of the call's.
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))

	client, err := sendora.NewClientFromEnv(sendora.WithLogger(logger))
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}

func ExampleWithIdempotencyKey() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// A key of the program's own for an order's confirmation, so that the
	// send, repeated after its deadline passed, goes once.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = client.Email.Send(ctx, sendora.Email{
		From:    sendora.Address{Email: "orders@example.se"},
		To:      []sendora.Address{{Email: "erik@example.com"}},
		Subject: "Your order 1042",
		Text:    "Thank you for your order.",
	}, sendora.WithIdempotencyKey("order-1042-confirmation"))
	if errors.Is(err, context.DeadlineExceeded) {
		log.Print("The send may have gone. Send it again later under the same key.")
	}
}

func ExampleEmailResource_Send() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	sent, err := client.Email.Send(context.Background(), sendora.Email{
		From:     sendora.Address{Email: "shop@example.se", Name: "Example AB"},
		To:       []sendora.Address{{Email: "anna@example.com"}},
		Subject:  "Your order",
		Text:     "Thank you for your order.",
		Metadata: map[string]string{"order_id": "1042"},
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Print(sent.MessageID)

	for _, recipient := range sent.Suppressed.Recipients() {
		log.Printf("left out a recipient: %s", recipient.Reason)
	}
}

func ExampleEmailResource_SendBatch() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	invoice := sendora.Email{
		From:    sendora.Address{Email: "invoices@example.se"},
		Subject: "Your invoice for September",
		Text:    "Your invoice is attached.",
	}
	maria, johan := invoice, invoice
	maria.To = []sendora.Address{{Email: "maria@example.com"}}
	johan.To = []sendora.Address{{Email: "johan@example.com"}}

	result, err := client.Email.SendBatch(context.Background(), []sendora.Email{maria, johan})
	if err != nil {
		log.Fatal(err)
	}

	// Each message is accepted or refused on its own.
	for _, item := range result.Results {
		switch item := item.(type) {
		case *sendora.AcceptedBatchItem:
			log.Printf("message %d went as %s", item.Index, item.MessageID)
		case *sendora.RefusedBatchItem:
			log.Printf("message %d was refused: %s", item.Index, item.Code)
		}
	}
}

func ExampleBroadcastsResource_Send() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	readers := map[string]string{"lena@example.com": "Lena", "omar@example.com": "Omar"}

	messages := make([]sendora.BroadcastMessageEntry, 0, len(readers))
	for address, firstName := range readers {
		messages = append(messages, sendora.BroadcastMessageEntry{
			To:            []sendora.Address{{Email: address}},
			Substitutions: map[string]string{"first_name": firstName},
		})
	}

	// Each message gets its reader's own unsubscribe link.
	accepted, err := client.Broadcasts.Send(context.Background(), sendora.SendBroadcastRequest{
		StreamID: "7c9e6679-7425-40de-944b-e07fc1f90ae7",
		From:     sendora.Address{Email: "news@example.se", Name: "Example News"},
		Subject:  "News for October, {{ first_name }}",
		Text:     "Here is the news for October.\n\nRather not get these? {{ unsubscribe_url }}",
		Tag:      "newsletter-2026-10",
		Messages: messages,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%s: %d stored, %d suppressed", accepted.BroadcastID, accepted.Total, accepted.Suppressed)
}

func ExampleBroadcastsResource_List() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	page, err := client.Broadcasts.List(context.Background(), sendora.BroadcastQuery{Limit: 20})
	if err != nil {
		log.Fatal(err)
	}

	for _, broadcast := range page.Broadcasts {
		log.Printf("%s: %d of %d released", broadcast.BroadcastID, broadcast.Released, broadcast.Total)
	}

	// The next page starts where this one ends.
	if page.Next != nil {
		log.Printf("more after %s", *page.Next)
	}
}

func ExampleBroadcastsResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	broadcast, err := client.Broadcasts.Get(context.Background(), "2f1c8a4e-3b6d-4f0a-9c21-7d5e6a8b9c01")
	if err != nil {
		log.Fatal(err)
	}

	switch broadcast.Status {
	case sendora.BroadcastStatusAccepted, sendora.BroadcastStatusProcessing:
		log.Printf("%d of %d released so far", broadcast.Released, broadcast.Total)
	case sendora.BroadcastStatusCompleted, sendora.BroadcastStatusCancelled:
		log.Printf("done: %d released, %d failed", broadcast.Released, broadcast.Failed)
	default:
		// A status newer than this release.
		log.Printf("the broadcast is %s", broadcast.Status)
	}
}

func ExampleBroadcastsResource_Cancel() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	cancelled, err := client.Broadcasts.Cancel(context.Background(), "2f1c8a4e-3b6d-4f0a-9c21-7d5e6a8b9c01")
	if errors.Is(err, sendora.ErrorCodeBroadcastNotOpen) {
		log.Print("The broadcast was completed or cancelled already.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%d messages held back", cancelled.Failed)
}

func ExampleMessagesResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	message, err := client.Messages.Get(context.Background(), "5f432ffd-c005-499b-aa3a-5b8a088ea20e")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("No message of this server has the id.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	for _, event := range message.Events {
		log.Printf("%s at %s", event.Type, event.At)
	}
}

func ExampleMessagesResource_Search() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The messages of the last day that bounced for at least one recipient.
	page, err := client.Messages.Search(context.Background(), sendora.MessageSearch{
		Status: []sendora.RecipientStatus{sendora.RecipientStatusBounced},
		From:   time.Now().Add(-24 * time.Hour),
		Limit:  20,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, message := range page.Messages {
		log.Print(message.MessageID)
	}

	// The next page starts where this one ends.
	if page.Next != nil {
		log.Printf("more after %s", *page.Next)
	}
}

func ExampleMessagesResource_SearchAll() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	for message, err := range client.Messages.SearchAll(context.Background(),
		sendora.MessageSearch{Tag: "invoice"}) {
		if err != nil {
			log.Fatal(err)
		}

		log.Print(message.MessageID)
	}
}

func ExampleInboundResource_Search() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The mail of the last week from one sender.
	page, err := client.Inbound.Search(context.Background(), sendora.InboundSearch{
		From:         "lisa@example.com",
		ReceivedFrom: time.Now().Add(-7 * 24 * time.Hour),
		Limit:        20,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, message := range page.Messages {
		log.Printf("%s at %s", message.InboundMessageID, message.ReceivedAt)
	}

	// The next page starts where this one ends.
	if page.Next != nil {
		log.Printf("more after %s", *page.Next)
	}
}

func ExampleInboundResource_SearchAll() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Every reply to a ticket, whose number its address carried after the
	// plus sign, as in support+ticket-42@example.se.
	ticket := sendora.InboundSearch{MailboxHash: new("ticket-42")}

	for message, err := range client.Inbound.SearchAll(context.Background(), ticket) {
		if err != nil {
			log.Fatal(err)
		}

		log.Print(message.InboundMessageID)
	}
}

func ExampleInboundResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	message, err := client.Inbound.Get(context.Background(), "4d1f8b2e-9c3a-4e7b-8f21-6a5d0c9e7b31")
	if err != nil {
		log.Fatal(err)
	}

	if !message.ContentAvailable {
		log.Print("The content is gone, since the stream's content window has passed.")

		return
	}

	if message.Authentication.DMARC != sendora.AuthVerdictPass {
		log.Print("The sender's domain did not vouch for the message.")
	}

	if message.Text != nil {
		log.Print(*message.Text)
	}
}

func ExampleInboundResource_Raw() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// A received message may be up to 35 MiB, which takes longer than the
	// default 30 seconds on a slow line.
	patient, err := client.With(sendora.WithAttemptTimeout(5 * time.Minute))
	if err != nil {
		log.Fatal(err)
	}

	inboundMessageID := "4d1f8b2e-9c3a-4e7b-8f21-6a5d0c9e7b31"

	raw, err := patient.Inbound.Raw(context.Background(), inboundMessageID)
	if errors.Is(err, sendora.ErrorCodeContentExpired) {
		log.Print("The content is gone, since the stream's content window has passed.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(inboundMessageID+".eml", raw, 0o600)
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleInboundResource_Attachment() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	inboundMessageID := "4d1f8b2e-9c3a-4e7b-8f21-6a5d0c9e7b31"

	message, err := client.Inbound.Get(context.Background(), inboundMessageID)
	if err != nil {
		log.Fatal(err)
	}

	for _, attachment := range message.Attachments {
		file, err := client.Inbound.Attachment(context.Background(), inboundMessageID, attachment.AttachmentID)
		if err != nil {
			log.Fatal(err)
		}

		log.Printf("attachment %d holds %d bytes", attachment.Position, len(file))
	}
}

func ExampleInboundDomainsResource_Create() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	domain, err := client.InboundDomains.Create(context.Background(), sendora.CreateInboundDomainRequest{
		StreamID: "b7d2e4f6-1a3c-4d5e-9f80-2c4e6a8b0d1f",
		Domain:   "post.example.se",
	})

	failure, refused := errors.AsType[*sendora.Error](err)
	if refused && failure.Code == sendora.ErrorCodeInboundDomainExists {
		if existing, found := failure.ExistingID(); found {
			log.Printf("The stream has a domain already: %s", existing)
		}

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	// The two records to create at the domain's DNS provider.
	log.Printf("MX %s %s", domain.MX.Host, domain.MX.Value)
	log.Printf("TXT %s %s", domain.TXT.Host, domain.TXT.Value)
}

func ExampleInboundDomainsResource_List() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := client.InboundDomains.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, domain := range list.Domains {
		if !domain.Verified {
			log.Printf("%s takes no mail until its records are in place", domain.InboundDomainID)
		}
	}
}

func ExampleInboundDomainsResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	domain, err := client.InboundDomains.Get(context.Background(), "6c2a9e1d-3f4b-4a8c-9d0e-1b2c3d4e5f60")
	if err != nil {
		log.Fatal(err)
	}

	// Mail to a domain that lost its records is deferred for 72 hours, and
	// refused after.
	if domain.UnverifiedAt != nil {
		log.Printf("its records went missing at %s", *domain.UnverifiedAt)
	}
}

func ExampleInboundDomainsResource_Verify() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	checked, err := client.InboundDomains.Verify(context.Background(), "6c2a9e1d-3f4b-4a8c-9d0e-1b2c3d4e5f60")
	if err != nil {
		log.Fatal(err)
	}

	if !checked.Verified {
		log.Printf("MX %s, TXT %s", checked.Check.MX, checked.Check.TXT)
	}
}

func ExampleInboundDomainsResource_Delete() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	err = client.InboundDomains.Delete(context.Background(), "6c2a9e1d-3f4b-4a8c-9d0e-1b2c3d4e5f60")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("No inbound domain of this server has the id.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleThisServerResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	server, err := client.Server.Get(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// A test server's key delivers nothing, so a program in production
	// refuses one when it starts.
	if server.Mode == sendora.ServerModeTest {
		log.Fatal("The key is a test server's, which delivers nothing.")
	}

	for _, limit := range server.Limits {
		log.Printf("%d of %d emails used this %s", limit.Used, limit.Limit, limit.Period)
	}
}

func ExampleStreamsResource_Create() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	stream, err := client.Streams.Create(context.Background(), sendora.CreateStreamRequest{
		Kind: sendora.StreamKindTransactional,
		Name: "Notices",
	})

	failure, refused := errors.AsType[*sendora.Error](err)
	if refused && failure.Code == sendora.ErrorCodeStreamExists {
		existing, _ := failure.ExistingID()
		log.Printf("The server has a stream of that name already: %s", existing)

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	// A send names the stream by its id.
	_, err = client.Email.Send(context.Background(), sendora.Email{
		From:     sendora.Address{Email: "service@example.se"},
		StreamID: stream.StreamID,
		To:       []sendora.Address{{Email: "erik@example.com"}},
		Subject:  "Planned maintenance on Sunday",
		Text:     "The service is down from 02:00 to 04:00.",
	})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleStreamsResource_List() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := client.Streams.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, stream := range list.Streams {
		if stream.ArchivedAt == nil {
			log.Printf("%s carries %s mail", stream.StreamID, stream.Kind)
		}
	}
}

func ExampleStreamsResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	stream, err := client.Streams.Get(context.Background(), "9b2f7c41-3e5d-4a8b-9c1e-2d3f4a5b6c7d")
	if err != nil {
		log.Fatal(err)
	}

	// An inbound stream receives the mail sent to its address.
	if stream.InboundAddress != nil {
		log.Printf("mail to %s arrives here", *stream.InboundAddress)
	}
}

func ExampleStreamsResource_Update() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// An inbound stream that keeps received content for a week, then for
	// the default of 30 days again.
	inbound := "9b2f7c41-3e5d-4a8b-9c1e-2d3f4a5b6c7d"

	_, err = client.Streams.Update(context.Background(), inbound, sendora.UpdateStreamRequest{ContentRetentionDays: 7})
	if err != nil {
		log.Fatal(err)
	}

	_, err = client.Streams.Update(context.Background(), inbound,
		sendora.UpdateStreamRequest{Name: "Support", ResetContentRetentionDays: true})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleStreamsResource_Archive() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	archived, err := client.Streams.Archive(context.Background(), "7c9e6679-7425-40de-944b-e07fc1f90ae7")
	if errors.Is(err, sendora.ErrorCodeDefaultStream) {
		log.Print("The server's default stream stays.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%s takes no new messages", archived.StreamID)
}

func ExampleSuppressionsResource_List() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The first page of a broadcast stream's list.
	page, err := client.Suppressions.List(context.Background(), sendora.SuppressionQuery{
		StreamID: "7c9e6679-7425-40de-944b-e07fc1f90ae7",
		Limit:    500,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, suppression := range page.Suppressions {
		log.Printf("suppressed since %s, as %s", suppression.CreatedAt, suppression.Reason)
	}

	// The next page starts where this one ends.
	if page.Next != nil {
		log.Printf("more after %s", *page.Next)
	}
}

func ExampleSuppressionsResource_ListAll() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	hardBounces := 0

	// The default stream's list, page by page.
	for suppression, err := range client.Suppressions.ListAll(context.Background(), sendora.SuppressionQuery{}) {
		if err != nil {
			log.Fatal(err)
		}

		if suppression.Reason == sendora.SuppressionReasonHardBounce {
			hardBounces++
		}
	}

	log.Printf("%d addresses bounced for good", hardBounces)
}

func ExampleSuppressionsResource_Delete() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The recipient's mailbox works again, after it bounced for good.
	err = client.Suppressions.Delete(context.Background(), sendora.DeleteSuppressionRequest{
		Address: "maja@example.com",
	})
	if errors.Is(err, sendora.ErrorCodeSpamComplaintLocked) || errors.Is(err, sendora.ErrorCodeUnsubscribeLocked) {
		log.Print("Only Sendora's support lifts that, at the recipient's own request.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleTrackingOptOutsResource_List() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	page, err := client.TrackingOptOuts.List(context.Background(), sendora.TrackingOptOutQuery{Limit: 1000})
	if err != nil {
		log.Fatal(err)
	}

	for _, optOut := range page.TrackingOptOuts {
		// Such an address comes off the list only with the recipient's new
		// consent.
		if optOut.Source == sendora.TrackingOptOutSourceRecipient {
			log.Printf("the recipient asked on %s", optOut.CreatedAt)
		}
	}

	// The next page starts where this one ends.
	if page.Next != nil {
		log.Printf("more after %s", *page.Next)
	}
}

func ExampleTrackingOptOutsResource_ListAll() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	erased := 0

	for optOut, err := range client.TrackingOptOuts.ListAll(context.Background(), sendora.TrackingOptOutQuery{}) {
		if err != nil {
			log.Fatal(err)
		}

		// An erasure leaves only a keyed hash of the address.
		if optOut.Address == nil {
			erased++
		}
	}

	log.Printf("%d addresses were erased", erased)
}

func ExampleTrackingOptOutsResource_Add() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The recipient asked in the program's own settings not to be tracked.
	optOut, err := client.TrackingOptOuts.Add(context.Background(),
		sendora.AddTrackingOptOutRequest{Address: "nils@example.com"})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("not tracked since %s", optOut.CreatedAt)
}

func ExampleTrackingOptOutsResource_Delete() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The recipient has agreed to tracking again.
	err = client.TrackingOptOuts.Delete(context.Background(),
		sendora.DeleteTrackingOptOutRequest{Address: "sara@example.com"})
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("The address was not on the list.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleTokensResource_List() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := client.Tokens.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, token := range list.Tokens {
		if token.RevokedAt == nil {
			log.Printf("%s works, made %s", token.TokenID, token.CreatedAt)
		}
	}
}

func ExampleTokensResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	token, err := client.Tokens.Get(context.Background(), "3b0c9e2f-6d4a-4e8b-8a1c-9f2d7e6c5b40")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("No key of this server has the id.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	if token.RevokedAt != nil {
		log.Printf("revoked at %s", *token.RevokedAt)
	}
}

func ExampleWebhooksResource_Create() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	created, err := client.Webhooks.Create(context.Background(), sendora.CreateWebhookRequest{
		URL:    "https://example.se/hooks/sendora",
		Events: []sendora.WebhookEventName{sendora.WebhookEventNameDelivered, sendora.WebhookEventNameBounced},
	})

	failure, refused := errors.AsType[*sendora.Error](err)
	if refused && failure.Code == sendora.ErrorCodeWebhookExists {
		existing, _ := failure.ExistingID()
		log.Printf("The server has a webhook for that URL already: %s", existing)

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	// The API never shows the secret again, so it goes at once where the
	// receiver reads it, for the program's user alone.
	err = os.WriteFile("/etc/my-app/sendora-webhook-secret", []byte(created.Secret), 0o600)
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleWebhooksResource_List() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := client.Webhooks.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, webhook := range list.Webhooks {
		if !webhook.Enabled {
			log.Printf("%s is switched off in the dashboard", webhook.WebhookID)
		}
	}
}

func ExampleWebhooksResource_Get() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	webhook, err := client.Webhooks.Get(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70")
	if err != nil {
		log.Fatal(err)
	}

	// While a secret is rolled, every delivery is signed with both.
	if len(webhook.Secrets) > 1 {
		log.Printf("%d live secrets, the oldest made %s", len(webhook.Secrets), webhook.Secrets[0].CreatedAt)
	}
}

func ExampleWebhooksResource_Delete() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	err = client.Webhooks.Delete(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("No webhook of this server has the id.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleWebhooksResource_ListDeliveries() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The first page of the deliveries that Sendora gave up on.
	page, err := client.Webhooks.ListDeliveries(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70",
		sendora.DeliveryQuery{Status: sendora.DeliveryStatusDead})
	if err != nil {
		log.Fatal(err)
	}

	for _, delivery := range page.Deliveries {
		if delivery.LastError != nil {
			log.Printf("%s failed with %s", delivery.Event, *delivery.LastError)
		}
	}

	// The next page starts where this one ends.
	if page.Next != nil {
		log.Printf("more after %s", *page.Next)
	}
}

func ExampleWebhooksResource_ListAllDeliveries() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	webhookID := "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70"
	dead := sendora.DeliveryQuery{Status: sendora.DeliveryStatusDead}

	// The endpoint works again, so each delivery that Sendora gave up on
	// goes once more.
	for delivery, err := range client.Webhooks.ListAllDeliveries(context.Background(), webhookID, dead) {
		if err != nil {
			log.Fatal(err)
		}

		_, err = client.Webhooks.Replay(context.Background(), webhookID, delivery.DeliveryID)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func ExampleWebhooksResource_Replay() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	replayed, err := client.Webhooks.Replay(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70",
		"9e8d7c6b-5a4f-4e3d-9c2b-1a0f9e8d7c60")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%s is %s again, after %d attempts", replayed.DeliveryID, replayed.Status, replayed.Attempts)
}

func ExampleWebhooksResource_CreateSecret() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The first step of rolling the secret: every delivery is now signed
	// with the old secret and the new one.
	created, err := client.Webhooks.CreateSecret(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70")
	if errors.Is(err, sendora.ErrorCodeSecretLimit) {
		log.Print("Delete the older secret first.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("/etc/my-app/sendora-webhook-secret", []byte(created.Secret), 0o600)
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleWebhooksResource_DeleteSecret() {
	client, err := sendora.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	webhookID := "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70"

	webhook, err := client.Webhooks.Get(context.Background(), webhookID)
	if err != nil {
		log.Fatal(err)
	}

	// The last step of rolling the secret, once the receiver verifies with
	// the new one: the oldest goes.
	err = client.Webhooks.DeleteSecret(context.Background(), webhookID, webhook.Secrets[0].SecretID)
	if errors.Is(err, sendora.ErrorCodeLastSecret) {
		log.Print("A webhook keeps one live secret at least.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleNewDomainNames() {
	domains := sendora.NewDomainNames("example.com", "example.se")

	for _, domain := range domains.Names() {
		log.Print(domain)
	}
}

func ExampleNewOldDKIMRecords() {
	old := sendora.NewOldDKIMRecords(sendora.OldDKIMRecord{
		Type:      sendora.TXTRecordTypeTXT,
		Host:      "s1._domainkey.example.se",
		KeepUntil: time.Date(2027, time.January, 4, 9, 15, 0, 0, time.UTC),
	})

	for _, record := range old.Records() {
		if time.Now().After(record.KeepUntil) {
			log.Printf("%s %s can be removed", record.Type, record.Host)
		}
	}
}

func ExampleNewSuppressedRecipients() {
	// What a test's stand-in for the API answers for a message that leaves
	// out the archive's address.
	accepted := sendora.AcceptedEmail{
		MessageID: "5f432ffd-c005-499b-aa3a-5b8a088ea20e",
		Status:    sendora.AcceptedEmailStatusAccepted,
		Suppressed: sendora.NewSuppressedRecipients(sendora.SuppressedRecipient{
			Address: "archive@example.se",
			Reason:  sendora.SuppressionReasonHardBounce,
		}),
	}

	for _, recipient := range accepted.Suppressed.Recipients() {
		log.Printf("%s left out a recipient: %s", accepted.MessageID, recipient.Reason)
	}
}

func ExampleServersResource_Create() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	created, err := account.Servers.Create(context.Background(), sendora.CreateServerRequest{
		Name: "Invoicing",
		Mode: sendora.ServerModeTest,
	})
	if errors.Is(err, sendora.ErrorCodeServerExists) {
		log.Print("The account has a server of that name already.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	// The API never shows the key's value again, so it goes at once where
	// the program that sends reads it, for the program's user alone.
	err = os.WriteFile("/etc/my-app/sendora-key", []byte(created.Token.Token), 0o600)
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleServersResource_List() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := account.Servers.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, server := range list.Servers {
		log.Printf("%s is %s, made %s", server.ServerID, server.Mode, server.CreatedAt)
	}
}

func ExampleServersResource_Get() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	server, err := account.Servers.Get(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("No server of the account has the id.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	if server.Mode == sendora.ServerModeTest {
		log.Print("The server delivers nothing.")
	}
}

func ExampleServersResource_Update() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	locked, err := account.Servers.Update(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70",
		sendora.UpdateServerRequest{
			SendsFrom:     sendora.SendsFromChosenDomains,
			ChosenDomains: sendora.NewDomainNames("example.se"),
		})
	if errors.Is(err, sendora.ErrorCodeDomainNotFound) {
		log.Print("The account does not have that sending domain.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%s sends only from %v", locked.ServerID, locked.ChosenDomains.Names())
}

func ExampleServersResource_Delete() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	err = account.Servers.Delete(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70")
	if errors.Is(err, sendora.ErrorCodeServerInFlight) {
		log.Print("The server's mail is still being delivered; try again once it has left.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleServerTokensResource_Create() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The first step of rotating a server's key: a new live key, which the
	// program moves to before the old one is revoked. The program only sends,
	// so its key can do no more.
	created, err := account.Servers.Tokens.Create(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70",
		sendora.CreateTokenRequest{Name: "Invoicing system", Access: sendora.TokenAccessSendOnly})
	if errors.Is(err, sendora.ErrorCodeTokenLimit) {
		log.Print("Revoke a key that no program uses first.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("/etc/my-app/sendora-key", []byte(created.Token), 0o600)
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleServerTokensResource_List() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := account.Servers.Tokens.List(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70")
	if err != nil {
		log.Fatal(err)
	}

	for _, token := range list.Tokens {
		if token.RevokedAt == nil {
			log.Printf("%s works, made %s", token.TokenID, token.CreatedAt)
		}
	}
}

func ExampleServerTokensResource_Get() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	token, err := account.Servers.Tokens.Get(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70",
		"3b0c9e2f-6d4a-4e8b-8a1c-9f2d7e6c5b40")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("The account has no such server, or the server no such key.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	if token.RevokedAt != nil {
		log.Printf("revoked at %s", *token.RevokedAt)
	}
}

func ExampleServerTokensResource_Revoke() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// The last step of rotating a server's key, once the program sends with
	// the new one: the old one stops working at once.
	err = account.Servers.Tokens.Revoke(context.Background(), "7c1e4d2a-0b9f-4a3e-8d6c-5e2f1a9b8c70",
		"3b0c9e2f-6d4a-4e8b-8a1c-9f2d7e6c5b40")
	if errors.Is(err, sendora.ErrorCodeLastToken) {
		log.Print("A server keeps one live key at least; create another first.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleDomainsResource_Create() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	domain, err := account.Domains.Create(context.Background(), sendora.CreateDomainRequest{Domain: "example.se"})

	failure, refused := errors.AsType[*sendora.Error](err)
	if refused && failure.Code == sendora.ErrorCodeDomainExists {
		existing, _ := failure.ExistingID()
		log.Printf("The account has the domain already: %s", existing)

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	// The two records to create at the domain's DNS provider.
	log.Printf("CNAME %s %s", domain.ReturnPath.Host, domain.ReturnPath.Value)
	log.Printf("TXT %s %s", domain.DKIM.Host, domain.DKIM.Value)
}

func ExampleDomainsResource_List() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := account.Domains.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, domain := range list.Domains {
		if !domain.Verified {
			log.Printf("%s sends no mail until its records are in place", domain.DomainID)
		}
	}
}

func ExampleDomainsResource_Get() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	domain, err := account.Domains.Get(context.Background(), "0d7f6a1e-4c0b-4b7e-9d3c-2a1f5e8b9c01")
	if err != nil {
		log.Fatal(err)
	}

	// A verified domain whose record went missing keeps sending for 24
	// hours, while the records are looked up hourly.
	if domain.FailingSince != nil {
		log.Printf("a record has been wrong since %s", *domain.FailingSince)
	}
}

func ExampleDomainsResource_Update() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// From now on, an email from the domain goes over TLS or bounces.
	domain, err := account.Domains.Update(context.Background(), "0d7f6a1e-4c0b-4b7e-9d3c-2a1f5e8b9c01",
		sendora.UpdateDomainRequest{RequireTLS: new(true)})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%s requires TLS: %t", domain.DomainID, domain.RequireTLS)
}

func ExampleDomainsResource_Verify() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	checked, err := account.Domains.Verify(context.Background(), "0d7f6a1e-4c0b-4b7e-9d3c-2a1f5e8b9c01")
	if err != nil {
		log.Fatal(err)
	}

	if !checked.Verified {
		log.Printf("return path %s, DKIM %s", checked.Check.ReturnPath, checked.Check.DKIM)
	}
}

func ExampleDomainsResource_CreateNewDKIMKey() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	domain, err := account.Domains.CreateNewDKIMKey(context.Background(), "0d7f6a1e-4c0b-4b7e-9d3c-2a1f5e8b9c01")
	if err != nil {
		log.Fatal(err)
	}

	// The record to add beside the one that is there. The old key signs until
	// Sendora finds it.
	if record := domain.NewDKIM; record != nil {
		log.Printf("%s %s %s", record.Type, record.Host, record.Value)
	}
}

func ExampleDomainsResource_DeleteNewDKIMKey() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	err = account.Domains.DeleteNewDKIMKey(context.Background(), "0d7f6a1e-4c0b-4b7e-9d3c-2a1f5e8b9c01")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("No new key waits. It may sign already.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleDomainsResource_Delete() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Mail from the domain is refused from then on.
	err = account.Domains.Delete(context.Background(), "0d7f6a1e-4c0b-4b7e-9d3c-2a1f5e8b9c01")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("The account has no domain of that id.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleTrackingDomainsResource_Create() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	host, err := account.TrackingDomains.Create(context.Background(),
		sendora.CreateTrackingDomainRequest{Host: "links.example.se"})
	if errors.Is(err, sendora.ErrorCodeTrackingHostNotVerified) {
		log.Print("Verify the sending domain example.se first.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}

	// The record to create at the domain's DNS provider within 7 days, with
	// any proxy in front of the DNS switched off for it.
	log.Printf("CNAME %s %s", host.CNAME.Host, host.CNAME.Value)
}

func ExampleTrackingDomainsResource_List() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	list, err := account.TrackingDomains.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, host := range list.TrackingDomains {
		if host.State != sendora.TrackingDomainStateReady {
			log.Printf("%s is %s, so new mail does not use it", host.TrackingDomainID, host.State)
		}
	}
}

func ExampleTrackingDomainsResource_Get() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	host, err := account.TrackingDomains.Get(context.Background(), "3f2b8c1e-6a7d-4e9f-8b10-5c4d3e2f1a09")
	if err != nil {
		log.Fatal(err)
	}

	// CAA records that keep Let's Encrypt from issuing the certificate need
	// one more beside them.
	if record := host.CAA.Record; record != nil {
		log.Printf("CAA %s %s", record.Host, record.Value)
	}
}

func ExampleTrackingDomainsResource_Verify() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	checked, err := account.TrackingDomains.Verify(context.Background(), "3f2b8c1e-6a7d-4e9f-8b10-5c4d3e2f1a09")
	if err != nil {
		log.Fatal(err)
	}

	// A proxy in front of the name, such as Cloudflare's, hides the record
	// from the check.
	if check := checked.CNAME.Check; check != nil && *check == sendora.TrackingCNAMECheckProxied {
		log.Print("Switch the proxy off for the CNAME record.")
	}
}

func ExampleTrackingDomainsResource_Delete() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// New mail stops using the host at once. Links in mail already sent keep
	// working while the CNAME record stays.
	err = account.TrackingDomains.Delete(context.Background(), "3f2b8c1e-6a7d-4e9f-8b10-5c4d3e2f1a09")
	if errors.Is(err, sendora.ErrorCodeNotFound) {
		log.Print("The account has no tracking domain of that id.")

		return
	}

	if err != nil {
		log.Fatal(err)
	}
}

func ExampleErasuresResource_Create() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// A person asked to be forgotten, under the right to erasure.
	erasure, err := account.Erasures.Create(context.Background(),
		sendora.CreateErasureRequest{Address: "britt@example.com"})
	if err != nil {
		log.Fatal(err)
	}

	// The erasure's id, which holds nothing of the person, to look its
	// outcome up by.
	log.Printf("erasure %s is %s", erasure.ErasureID, erasure.Status)
}

func ExampleErasuresResource_Get() {
	account, err := sendora.NewAccountClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	erasure, err := account.Erasures.Get(context.Background(), "6f1d2c3b-4a5e-4f60-8b7a-9c8d7e6f5a41")
	if err != nil {
		log.Fatal(err)
	}

	switch erasure.Status {
	case sendora.ErasureStatusDone:
		log.Printf("%d sent and %d received messages erased", *erasure.Messages, *erasure.ReceivedMessages)
	case sendora.ErasureStatusPending:
		log.Print("Not erased yet.")
	default:
		log.Printf("The erasure is %s.", erasure.Status)
	}
}

func ExampleError() {
	// What a send returned when its one recipient was suppressed.
	var err error = sendora.ErrorFromResponse(http.StatusUnprocessableEntity, nil, []byte(`{
		"error": "recipient_suppressed",
		"message": "Every recipient is on the suppression list of this stream.",
		"streamId": "3d1a2b4c-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
		"suppressed": [{"address": "anna@example.com", "reason": "hard_bounce"}]
	}`))

	var undeliverable []string

	failure, ok := errors.AsType[*sendora.Error](err)
	if ok && failure.Code == sendora.ErrorCodeRecipientSuppressed {
		for _, recipient := range failure.SuppressedRecipients() {
			if recipient.Reason == sendora.SuppressionReasonHardBounce {
				undeliverable = append(undeliverable, recipient.Address)
			}
		}
	}

	_ = undeliverable
}

func ExampleErrorFromResponse() {
	// A test's stand-in for the API answers a send as a rate limit does.
	failure := sendora.ErrorFromResponse(http.StatusTooManyRequests, http.Header{"Retry-After": {"12"}}, []byte(`{
		"error": "rate_limited",
		"message": "This server may send 60 emails per minute. Try again in 12 seconds.",
		"scope": "server",
		"limit": 60,
		"retryAfter": 12
	}`))

	wait, _ := failure.RetryAfter()
	log.Printf("%v; retryable: %t, after %v", failure, failure.Retryable(), wait)
}

func ExampleVerifyWebhook() {
	// The secret that the webhook's creation showed once.
	secret := os.Getenv("MY_APP_SENDORA_WEBHOOK_SECRET")

	// The program's own records, which a database would hold.
	var handled, undeliverable sync.Map

	http.HandleFunc("POST /webhooks/sendora", func(writer http.ResponseWriter, request *http.Request) {
		// The body as it came, before anything parses it, up to the 20 MiB
		// of the largest delivery.
		body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, 20<<20))
		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)

			return
		}

		event, err := sendora.VerifyWebhook(body, request.Header.Get("Sendora-Signature"), secret)
		if errors.Is(err, sendora.ErrInvalidArgument) {
			// No secret is set: a 500, which Sendora retries.
			writer.WriteHeader(http.StatusInternalServerError)

			return
		}

		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)

			return
		}

		// A delivery can arrive more than once, so each is handled once.
		if _, seen := handled.LoadOrStore(event.Info().ID, true); seen {
			writer.WriteHeader(http.StatusNoContent)

			return
		}

		switch event := event.(type) {
		case *sendora.BouncedEvent:
			if event.Details.Hard {
				undeliverable.Store(event.Recipient, event.OccurredAt)
			}
		default:
			// Every other event, and those newer than this release.
		}

		writer.WriteHeader(http.StatusNoContent)
	})
}

func ExampleWithTolerance() {
	secret := os.Getenv("MY_APP_SENDORA_WEBHOOK_SECRET")

	http.HandleFunc("POST /webhooks/sendora", func(writer http.ResponseWriter, request *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, 20<<20))
		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)

			return
		}

		// A server whose clock is kept in step allows a minute, so that a
		// captured delivery goes stale sooner.
		event, err := sendora.VerifyWebhook(body, request.Header.Get("Sendora-Signature"), secret,
			sendora.WithTolerance(time.Minute))
		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)

			return
		}

		_ = event

		writer.WriteHeader(http.StatusNoContent)
	})
}

func ExampleNewWebhookHandler() {
	// The program's own record of the addresses that bounced, which a
	// database would hold. Storing one again changes nothing, so a delivery
	// that arrives twice does no harm.
	var undeliverable sync.Map

	// An empty secret fails here, so a program whose variable is unset stops
	// at startup.
	handler, err := sendora.NewWebhookHandler(os.Getenv("MY_APP_SENDORA_WEBHOOK_SECRET"),
		func(_ context.Context, event sendora.Event) error {
			if bounced, ok := event.(*sendora.BouncedEvent); ok && bounced.Details.Hard {
				undeliverable.Store(bounced.Recipient, bounced.OccurredAt)
			}

			// nil answers 204, and an error 500, which Sendora retries.
			return nil
		})
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("POST /webhooks/sendora", handler)

	// A server's zero value sets no limit on how long a request may take.
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       time.Minute,
	}
	log.Fatal(server.ListenAndServe())
}

func ExampleWithHandlerLogger() {
	// Each refused request, at debug level, with its status and its code
	// alone, so that a secret that no longer matches shows in the logs.
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))

	handler, err := sendora.NewWebhookHandler(os.Getenv("MY_APP_SENDORA_WEBHOOK_SECRET"),
		func(context.Context, sendora.Event) error { return nil }, sendora.WithHandlerLogger(logger))
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("POST /webhooks/sendora", handler)
}
