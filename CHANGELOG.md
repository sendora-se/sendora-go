# Changelog

## 1.6.0

- Sendora now sends a message to its other recipients when some are on the
  stream's suppression list. Until now, the API refused the whole message. The
  new `Suppressed` of `AcceptedEmail`, and of `AcceptedBatchItem` in a batch,
  lists each recipient that the message left out. Nothing else tells your
  program, so have it read the list.
- That list is of the new type `SuppressedRecipients`. Its `Recipients()`
  returns a slice, and `NewSuppressedRecipients` makes a list for a test. `==`
  compares it, so two accepted messages can still be compared too.
- `ErrorCodeRecipientSuppressed` now means that every recipient is on the list.
- `Suppressed` on a message of the log lists those that it left out, each a
  `SuppressedMessageRecipient` with its `Kind` too. A search for a `Recipient`
  also finds a message that left the address out.
- None of these prints an address. An answer that lacks `suppressed`, such as
  an older one in your tests, reads as an empty list.
- If a message of a broadcast lacks more than 100 substitutions, the error's
  `Message` says how many more, as the API's message does.

## 1.5.0

- The API now refuses to erase an address that the account itself sends
  from, such as `info@example.com`. `Erasures.Create` then fails with the new
  error code `address_is_sender`, `ErrorCodeAddressIsSender`.
- The new `AllowSender` of `CreateErasureRequest` erases everything sent from
  such an address too, when it is true. Nobody can bring that email back, so
  never set it in a program that erases people by itself.
- `Messages` of an `Erasure` counts the sent messages to or from the address.
  Until now, it counted those to it.
- The documentation says that `From` in an `InboundSearch` also finds messages
  that name the address in another header, such as `Sender` or `Cc`.

## 1.4.2

- The documentation says what a `TimelineEventTypeFeedback` is: a report from
  the receiver, whose kind stands in `Details`. Only `abuse` and `fraud` are
  spam complaints. Until now, it called every such event one.
- The documentation of `Attachment` says that Sendora leaves out the
  parameters of a file's type other than the charset. Until now, it said that
  the API refuses such a type, which it no longer does. No code changes.

## 1.4.1

- The documentation and the README say what a cancel of a broadcast does now.
  It also stops the messages that wait at the mail server, and works on a
  completed broadcast while any of them waits. After it, `Released` counts
  only the messages that had left. A message that it stopped has the status
  `MessageStatusFailed`.
- They say that `tracking_unavailable` means that Sendora has withdrawn
  tracking from the account.
- The documentation of `Attachment` says that a `Name` may be a path, whose
  last part counts. A file whose `ContentID` the HTML does not name goes as
  an ordinary attachment. No code changes.

## 1.4.0

- A domain can get a new DKIM key while its mail goes on. Create one with the
  new `Domains.CreateNewDKIMKey`, and add the DNS record in `NewDKIM`. The
  old key signs until Sendora finds that record. `Domains.DeleteNewDKIMKey`
  drops a new key that still waits. An administrator can do both in the
  dashboard.
- Every sending domain in an answer has `NewDKIM` and `OldDKIM`. An
  `OldDKIMRecord` names the record of an earlier key, which may go after
  `KeepUntil`. The list is of the new type `OldDKIMRecords`, which
  `NewOldDKIMRecords` makes. `==` compares it, so two domains can still be
  compared too.
- The `DomainCheck` that `Domains.Verify` returns has `NewDKIM`.

## 1.3.2

- `Inbound.Get`, `Inbound.Raw` and `Inbound.Attachment` return an error that
  wraps `ErrInvalidArgument` before any request if the message's id is
  `domains`. The API has another route there. Until now, `Inbound.Get`
  returned an empty message. No other call changes.
- The test server in `sendoratest` answers a replay as the API does: the
  delivery keeps its count of attempts.

## 1.3.1

- The documentation of `TimelineEvent`, `BouncedDetails` and
  `DeferredDetails` says whose words an event's text holds: the receiver's,
  or Sendora's when the receiver gave no reply. That of
  `RecipientStatusBounced` and `BouncedEvent` also names the bounces that no
  receiver gave, such as when Sendora finds no mail server for the domain.
- The documentation of `Hard` no longer says that the address is on the
  suppression list. A bounce from before you lifted the address does not
  put it back. No code changes.

## 1.3.0

- A domain's email can go over TLS or not at all. Set `RequireTLS` with the
  new `Domains.Update` and its `UpdateDomainRequest`, or on the
  `CreateDomainRequest` as you add the domain. It is a `*bool`, which
  `new(true)` sets. An email that the receiving mail server cannot take over
  TLS then bounces, and its address is not suppressed. An administrator can
  do the same in the dashboard.
- Every sending domain in an answer has `RequireTLS`. It is `false` unless
  somebody sets it.

## 1.2.0

- A server key can be made to only send. `CreateTokenRequest` has the new
  field `Access`, which can be `sendora.TokenAccessSendOnly`, and
  `CreateServerRequest` has `TokenAccess` for the server's first key. Left
  empty, a key has full access to its server, as every key made before has.
  In the dashboard, choose between the two as you create the key.
- A send-only key sends email, batches and broadcasts, signs in to SMTP and
  reads its own server. Every other call with it fails with the new error
  code `send_only_key`, `sendora.ErrorCodeSendOnlyKey`.
- Every key in an answer has `Access`, of the new type `TokenAccess`, which
  never changes.
- The documentation of a suppression says which message its `MessageID`
  names, and that its `CreatedAt` moves when a spam complaint or an
  unsubscribe replaces another reason.
- The documentation of an attachment's `ContentType` says that a text file
  may name its charset, as in `text/plain; charset=iso-8859-1`. Without
  one, Sendora labels a text file `utf-8` when its bytes are valid UTF-8.

## 1.1.0

- A server can be locked to chosen sending domains. `CreateServerRequest`
  and `UpdateServerRequest` set the new `SendsFrom` and `ChosenDomains`, and
  an administrator can do the same in the dashboard. An update leaves out a
  `Name` that is empty, so it can change the domains alone.
- Every server in an answer has both fields. `ChosenDomains` is a list of
  the new type `DomainNames`, which `NewDomainNames` makes. `==` compares
  it, so a struct that holds a server can still be compared too.
- A send on a locked server from any other domain fails with the new error
  code `from_domain_not_allowed`, `sendora.ErrorCodeFromDomainNotAllowed`.
  The other new code, `domain_not_found`, `sendora.ErrorCodeDomainNotFound`,
  says that the account has no sending domain of a chosen name.
- `SendingDomains` from `Server.Get` of a locked server holds the verified
  ones of its chosen domains. The documentation says so, and that a test
  server may also send from any address at `simulator.sendora.se`.

## 1.0.4

- `VerifyWebhook` and the webhook handler check a delivery eight times
  faster, with a sixth of the memory. On Sendora's largest delivery, of
  20 MiB, they made an allocation for each byte of the body. A busy
  machine could then take longer than the 10 seconds that Sendora waits
  for an answer. No call changes.

## 1.0.3

- A `sendoratest.Server` answers `Streams.Update` with the API reference's
  new example, a stream named "Status updates" in place of
  "Driftinformation". No call changes.

## 1.0.2

- The README and the package's documentation say that `payment_required`
  means an unpaid invoice, a paused payment, or a plan that does not include
  broadcasts. It no longer names a first payment or an ended subscription,
  since an account with no subscription in force sends on Free. No call
  changes.

## 1.0.1

- The README, the skill and the package's documentation say that Sendora
  handles transactional email, broadcasts and inbound email, not
  transactional email alone. No call changes.

## 1.0.0

- The first stable release. From 1.0.0 on, no 1.x release breaks your
  code. A renamed or removed name, a changed type or signature, or a
  changed default would need a new major version, under a new import
  path. A minor adds functions, methods, fields, constants, values of a
  fixed set or events, and may raise the oldest Go that the module needs.
  A patch fixes a bug. No call changes from 0.1.1.
- The README promises that Sendora's packages never put an email address,
  a subject or a message's content in your logs, traces, metrics or error
  reports. It also says that a `sendoratest.Server`, and each `Send` that
  it records, print what they hold, the body included.

## 0.1.1

- The README, the skill and the doc comments say that a server holds up
  to ten live keys, so each system can have its own. The account still
  holds up to two. No call changes.

## 0.1.0

- `*sendora.Client` for a server key, and `*sendora.AccountClient` for an
  account key. `NewClient` and `NewAccountClient` take the key, and
  `NewClientFromEnv` and `NewAccountClientFromEnv` read it from the
  environment. Options set the API's address, the timeout of each attempt,
  the retries, a logger and your own `http.Client`.
- A resource on each client for every part of the API. The server's client
  covers sending, the message log, broadcasts, received mail, streams,
  suppressions, the not-tracked list, keys, webhooks and the server's
  limits. The account's client covers servers, domains, tracking domains
  and erasures. A search or a list returns one page, and its twin, such as
  `SearchAll`, walks every page as an `iter.Seq2`.
- `VerifyWebhook` checks a webhook's signature and returns its event.
  `NewWebhookHandler` receives webhooks on `net/http`.
- `*sendora.Error` for every failure of a call, with its `ErrorCode`.
- `sendoratest`, a stand-in Sendora for your tests, with signed examples of
  every webhook event.
- `Version` is the version that each request names in its User-Agent.
