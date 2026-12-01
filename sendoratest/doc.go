// Package sendoratest holds helpers for the tests of a program that uses
// the package sendora. Keep it out of production code.
//
// [NewServer] starts a stand-in Sendora in memory. Its clients are the
// package sendora's own, so a test calls the code that the program runs, and
// reads back what was sent:
//
//	func TestReceipt(t *testing.T) {
//		stub := sendoratest.NewServer(t)
//
//		_, err := stub.Client().Email.Send(t.Context(), sendora.Email{
//			From:    sendora.Address{Email: "notices@example.se"},
//			To:      []sendora.Address{{Email: "anna@example.com"}},
//			Subject: "Your order",
//			Text:    "Thank you for your order.",
//		})
//		if err != nil {
//			t.Fatal(err)
//		}
//
//		if sent := stub.Sent(); len(sent) != 1 || sent[0].Emails[0].Subject != "Your order" {
//			t.Fatalf("sent %d messages", len(sent))
//		}
//	}
//
// [EventJSON] and [WebhookRequest] give a signed delivery of each event, as
// Sendora posts it to a webhook, for a test of the program's own handler.
// The package depends on no test framework beyond [testing.TB].
package sendoratest
