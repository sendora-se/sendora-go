# Changelog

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
