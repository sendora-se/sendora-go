# Changelog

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
