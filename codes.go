package sendora

// ErrorCode says what went wrong: each code that the API refuses a call
// with, and the SDK's own five, for a call that got no answer or an answer
// that this release cannot read, and for a webhook that fails its check.
//
// An ErrorCode is an error too, as a syscall.Errno is, so errors.Is finds a
// code anywhere in a chain of wrapped errors:
//
//	if errors.Is(err, sendora.ErrorCodeNotFound) {
//		return nil
//	}
//
// A code newer than this release comes through as the API sent it, so give
// a switch over one a default.
//
//nolint:errname // an ErrorCode is an error, as syscall.Errno is, so that errors.Is matches a code
type ErrorCode string

// The codes that the API refuses a call with, and then the SDK's own.
//
//nolint:errname // each code is named by its type, as every fixed set's values are
const (
	// ErrorCodeAccountNotActive is a 403: the account is closed, or not yet
	// approved for a live server's sends.
	ErrorCodeAccountNotActive ErrorCode = "account_not_active"
	// ErrorCodeAccountPaused is a 403: Sendora has paused the account.
	ErrorCodeAccountPaused ErrorCode = "account_paused"
	// ErrorCodeAddressIsSender is a 409: the account itself sends from the
	// address to erase, and AllowSender is not true.
	ErrorCodeAddressIsSender ErrorCode = "address_is_sender"
	// ErrorCodeBroadcastNotOpen is a 409: the broadcast is cancelled already,
	// or completed with no message left to stop.
	ErrorCodeBroadcastNotOpen ErrorCode = "broadcast_not_open"
	// ErrorCodeContentExpired is a 410: the received message's content is
	// gone, since its stream's window has passed.
	ErrorCodeContentExpired ErrorCode = "content_expired"
	// ErrorCodeContentUnreadable is a 409: the received message's stored
	// content cannot be opened. Sendora has been told.
	ErrorCodeContentUnreadable ErrorCode = "content_unreadable"
	// ErrorCodeDailyCapReached is a 429: the account's daily cap is used up
	// until [Error.ResetsAt], the next midnight in UTC.
	ErrorCodeDailyCapReached ErrorCode = "daily_cap_reached"
	// ErrorCodeDefaultStream is a 409: a server's default stream cannot be
	// archived.
	ErrorCodeDefaultStream ErrorCode = "default_stream"
	// ErrorCodeDomainExists is a 409: the account already has that domain,
	// which [Error.ExistingID] gives.
	ErrorCodeDomainExists ErrorCode = "domain_exists"
	// ErrorCodeDomainNotFound is a 422: the account has no sending domain of
	// a chosen name, which the message names.
	ErrorCodeDomainNotFound ErrorCode = "domain_not_found"
	// ErrorCodeDomainReserved is a 400: the name is Sendora's own, or a
	// return-path host, so no account can receive on it.
	ErrorCodeDomainReserved ErrorCode = "domain_reserved"
	// ErrorCodeFromDomainNotAllowed is a 422: the server is locked to chosen
	// sending domains, and the From domain is not one of them.
	ErrorCodeFromDomainNotAllowed ErrorCode = "from_domain_not_allowed"
	// ErrorCodeFromDomainNotVerified is a 422: the From domain is not a
	// verified sending domain of the account.
	ErrorCodeFromDomainNotVerified ErrorCode = "from_domain_not_verified"
	// ErrorCodeIdempotencyKeyMismatch is a 422: the idempotency key was
	// already used for a different request.
	ErrorCodeIdempotencyKeyMismatch ErrorCode = "idempotency_key_mismatch"
	// ErrorCodeIdempotencyKeyRequired is a 400: a batch send needs an
	// idempotency key.
	ErrorCodeIdempotencyKeyRequired ErrorCode = "idempotency_key_required"
	// ErrorCodeInboundDomainExists is a 409: the stream already has a domain,
	// which [Error.ExistingID] gives, or another account holds the name
	// verified.
	ErrorCodeInboundDomainExists ErrorCode = "inbound_domain_exists"
	// ErrorCodeInboundStreamExists is a 409: a server has one inbound stream
	// at a time, which [Error.ExistingID] gives.
	ErrorCodeInboundStreamExists ErrorCode = "inbound_stream_exists"
	// ErrorCodeInvalidRequest is a 400: the body, the query or a header does
	// not match the route. [Error.Issues] says how.
	ErrorCodeInvalidRequest ErrorCode = "invalid_request"
	// ErrorCodeLastSecret is a 409: a webhook's only live secret cannot be
	// deleted. Create another first.
	ErrorCodeLastSecret ErrorCode = "last_secret"
	// ErrorCodeLastToken is a 409: a server's only live key cannot be
	// revoked. Create another first.
	ErrorCodeLastToken ErrorCode = "last_token"
	// ErrorCodeListUnsubscribeReserved is a 422: Sendora writes a broadcast's
	// List-Unsubscribe pair itself, so no message may.
	ErrorCodeListUnsubscribeReserved ErrorCode = "list_unsubscribe_reserved"
	// ErrorCodeModeImmutable is a 400: a server's mode is fixed when it is
	// created.
	ErrorCodeModeImmutable ErrorCode = "mode_immutable"
	// ErrorCodeMonthlyCapReached is a 429: the monthly cap is used up until
	// [Error.ResetsAt]. [Error.Scope] says whose.
	ErrorCodeMonthlyCapReached ErrorCode = "monthly_cap_reached"
	// ErrorCodeNotForConnections is a 403: a connected app called an
	// operation that no tool of the MCP server calls.
	ErrorCodeNotForConnections ErrorCode = "not_for_connections"
	// ErrorCodeNotFound is a 404: no such id is on this server or account.
	ErrorCodeNotFound ErrorCode = "not_found"
	// ErrorCodePaymentRequired is a 402: an invoice is unpaid, payment is
	// paused, or the account's plan does not include broadcasts.
	ErrorCodePaymentRequired ErrorCode = "payment_required"
	// ErrorCodeRateLimited is a 429: more was sent within a minute than the
	// limit allows. Call again after [Error.RetryAfter].
	ErrorCodeRateLimited ErrorCode = "rate_limited"
	// ErrorCodeReadOnlyConnection is a 403: a connected app may only read
	// here.
	ErrorCodeReadOnlyConnection ErrorCode = "read_only_connection"
	// ErrorCodeRecipientSuppressed is a 422: every recipient is suppressed on
	// the stream. [Error.SuppressedRecipients] says why.
	ErrorCodeRecipientSuppressed ErrorCode = "recipient_suppressed"
	// ErrorCodeRequestTooLarge is a 413: the body is larger than the route
	// takes.
	ErrorCodeRequestTooLarge ErrorCode = "request_too_large"
	// ErrorCodeSecretLimit is a 409: the webhook already holds as many live
	// secrets as it may, which [Error.Max] gives. Delete one first.
	ErrorCodeSecretLimit ErrorCode = "secret_limit"
	// ErrorCodeSendOnlyKey is a 403: the server key can only send, and the
	// call needs one with full access.
	ErrorCodeSendOnlyKey ErrorCode = "send_only_key"
	// ErrorCodeSendingDisabled is a 503: sending is disabled for everyone for
	// the moment. Call again after a while.
	ErrorCodeSendingDisabled ErrorCode = "sending_disabled"
	// ErrorCodeServerExists is a 409: the account already has a server with
	// that name.
	ErrorCodeServerExists ErrorCode = "server_exists"
	// ErrorCodeServerInFlight is a 409: the server's messages are still being
	// delivered. Call again once they have left.
	ErrorCodeServerInFlight ErrorCode = "server_in_flight"
	// ErrorCodeServerLimit is a 409: the account has as many servers as it
	// may, which [Error.Max] gives.
	ErrorCodeServerLimit ErrorCode = "server_limit"
	// ErrorCodeServerReserved is a 409: this server sends Sendora's own
	// mail. It cannot be renamed, locked to domains or removed.
	ErrorCodeServerReserved ErrorCode = "server_reserved"
	// ErrorCodeSpamComplaintLocked is a 403: the recipient reported a message
	// as spam. Only Sendora's support lifts that.
	ErrorCodeSpamComplaintLocked ErrorCode = "spam_complaint_locked"
	// ErrorCodeStreamArchived is a 422: the stream is archived and takes no
	// new messages.
	ErrorCodeStreamArchived ErrorCode = "stream_archived"
	// ErrorCodeStreamExists is a 409: the server already has a stream with
	// this name, which [Error.ExistingID] gives.
	ErrorCodeStreamExists ErrorCode = "stream_exists"
	// ErrorCodeStreamKindNotAllowed is a 422: a test server has no inbound
	// stream.
	ErrorCodeStreamKindNotAllowed ErrorCode = "stream_kind_not_allowed"
	// ErrorCodeStreamNotBroadcast is a 422: a broadcast goes on a broadcast
	// stream, and the stream named is not one.
	ErrorCodeStreamNotBroadcast ErrorCode = "stream_not_broadcast"
	// ErrorCodeStreamNotFound is a 422: the stream named is none of this
	// server's.
	ErrorCodeStreamNotFound ErrorCode = "stream_not_found"
	// ErrorCodeStreamNotSendable is a 422: an inbound stream receives mail,
	// and sends none.
	ErrorCodeStreamNotSendable ErrorCode = "stream_not_sendable"
	// ErrorCodeStreamPaused is a 422: Sendora has paused the stream after
	// complaints, until support resumes it.
	ErrorCodeStreamPaused ErrorCode = "stream_paused"
	// ErrorCodeSubstitutionMissing is a 422: a message lacks a substitution
	// that the content names. [Error.Index] and [Error.Keys] say which.
	ErrorCodeSubstitutionMissing ErrorCode = "substitution_missing"
	// ErrorCodeTestAddressOnLiveServer is a 422: a live server never sends to
	// the simulator's addresses, which [Error.Addresses] lists.
	ErrorCodeTestAddressOnLiveServer ErrorCode = "test_address_on_live_server"
	// ErrorCodeTestServerOnly is a 403: a connected app may create a secret,
	// or do what cannot be undone, on a test server alone.
	ErrorCodeTestServerOnly ErrorCode = "test_server_only"
	// ErrorCodeTokenLimit is a 409: the server or the account already holds
	// as many live keys as it may, which [Error.Max] gives. Revoke one first.
	ErrorCodeTokenLimit ErrorCode = "token_limit"
	// ErrorCodeTrackingDomainExists is a 409: the account already has that
	// host, or a host on its sending domain, which [Error.ExistingID] gives.
	ErrorCodeTrackingDomainExists ErrorCode = "tracking_domain_exists"
	// ErrorCodeTrackingDomainLimit is a 409: the account has as many tracking
	// domains as it may.
	ErrorCodeTrackingDomainLimit ErrorCode = "tracking_domain_limit"
	// ErrorCodeTrackingHostIsSendingDomain is a 422: the host is a sending
	// domain itself, while a tracking domain is a subdomain of one.
	ErrorCodeTrackingHostIsSendingDomain ErrorCode = "tracking_host_is_sending_domain"
	// ErrorCodeTrackingHostNotVerified is a 422: the host is not under a
	// verified sending domain of this account.
	ErrorCodeTrackingHostNotVerified ErrorCode = "tracking_host_not_verified"
	// ErrorCodeTrackingHostTaken is a 409: another account holds the host,
	// and its sending domain is still verified.
	ErrorCodeTrackingHostTaken ErrorCode = "tracking_host_taken"
	// ErrorCodeTrackingNotConfirmed is a 409: an administrator has not yet
	// switched tracking on in the dashboard.
	ErrorCodeTrackingNotConfirmed ErrorCode = "tracking_not_confirmed"
	// ErrorCodeTrackingUnavailable is a 403: Sendora has withdrawn tracking
	// from the account.
	ErrorCodeTrackingUnavailable ErrorCode = "tracking_unavailable"
	// ErrorCodeUnauthorized is a 401: the key is missing, malformed or
	// revoked.
	ErrorCodeUnauthorized ErrorCode = "unauthorized"
	// ErrorCodeUnsubscribeLocked is a 403: the recipient unsubscribed
	// themselves. Only Sendora's support lifts that.
	ErrorCodeUnsubscribeLocked ErrorCode = "unsubscribe_locked"
	// ErrorCodeUnsubscribePlaceholderMissing is a 422: a broadcast's message
	// must carry its unsubscribe link in every part.
	ErrorCodeUnsubscribePlaceholderMissing ErrorCode = "unsubscribe_placeholder_missing"
	// ErrorCodeUnverifiedDomainLimit is a 409: the account has as many
	// unverified domains as it may, which [Error.Max] gives.
	ErrorCodeUnverifiedDomainLimit ErrorCode = "unverified_domain_limit"
	// ErrorCodeWebhookExists is a 409: the server already has a webhook for
	// that URL, which [Error.ExistingID] gives.
	ErrorCodeWebhookExists ErrorCode = "webhook_exists"
	// ErrorCodeWebhookLimit is a 409: the server has as many webhooks as it
	// may, which [Error.Max] gives.
	ErrorCodeWebhookLimit ErrorCode = "webhook_limit"
	// ErrorCodeWrongTokenKind is a 403: the key is of the other kind, a
	// server key where an account key is needed or the reverse.
	ErrorCodeWrongTokenKind ErrorCode = "wrong_token_kind"

	// ErrorCodeConnectionFailed means that no answer came, since the
	// connection to the API failed, or that the answer broke HTTP.
	ErrorCodeConnectionFailed ErrorCode = "connection_failed"
	// ErrorCodeTimeout means that no answer came in time: the attempt's
	// timeout passed, or the bound of a dial or a TLS handshake, or the
	// Timeout of a client given through [WithHTTPClient].
	ErrorCodeTimeout ErrorCode = "timeout"
	// ErrorCodeUnexpectedResponse means that the API's answer is not one that
	// this release can read, or that a webhook's signed body is no event.
	// From a 2xx answer, the call took effect, so do not repeat it.
	ErrorCodeUnexpectedResponse ErrorCode = "unexpected_response"
	// ErrorCodeInvalidSignature means that a webhook's signature is missing
	// or malformed, or does not match its body under the secret.
	ErrorCodeInvalidSignature ErrorCode = "invalid_signature"
	// ErrorCodeStaleSignature means that a webhook's signed time is further
	// from now than the verifier's tolerance.
	ErrorCodeStaleSignature ErrorCode = "stale_signature"
)

// Error returns the code alone.
func (code ErrorCode) Error() string {
	return string(code)
}

// The code as a log line shows it: unknown for a code that this release
// does not know, which could hold anything.
func (code ErrorCode) logged() string {
	switch code {
	case ErrorCodeAccountNotActive, ErrorCodeAccountPaused, ErrorCodeAddressIsSender, ErrorCodeBroadcastNotOpen,
		ErrorCodeContentExpired, ErrorCodeContentUnreadable, ErrorCodeDailyCapReached,
		ErrorCodeDefaultStream, ErrorCodeDomainExists, ErrorCodeDomainNotFound, ErrorCodeDomainReserved,
		ErrorCodeFromDomainNotAllowed, ErrorCodeFromDomainNotVerified, ErrorCodeIdempotencyKeyMismatch,
		ErrorCodeIdempotencyKeyRequired,
		ErrorCodeInboundDomainExists, ErrorCodeInboundStreamExists, ErrorCodeInvalidRequest,
		ErrorCodeLastSecret, ErrorCodeLastToken, ErrorCodeListUnsubscribeReserved, ErrorCodeModeImmutable,
		ErrorCodeMonthlyCapReached, ErrorCodeNotForConnections, ErrorCodeNotFound, ErrorCodePaymentRequired,
		ErrorCodeRateLimited, ErrorCodeReadOnlyConnection, ErrorCodeRecipientSuppressed,
		ErrorCodeRequestTooLarge, ErrorCodeSecretLimit, ErrorCodeSendOnlyKey, ErrorCodeSendingDisabled,
		ErrorCodeServerExists,
		ErrorCodeServerInFlight, ErrorCodeServerLimit, ErrorCodeServerReserved, ErrorCodeSpamComplaintLocked,
		ErrorCodeStreamArchived, ErrorCodeStreamExists, ErrorCodeStreamKindNotAllowed,
		ErrorCodeStreamNotBroadcast, ErrorCodeStreamNotFound, ErrorCodeStreamNotSendable,
		ErrorCodeStreamPaused, ErrorCodeSubstitutionMissing, ErrorCodeTestAddressOnLiveServer,
		ErrorCodeTestServerOnly, ErrorCodeTokenLimit, ErrorCodeTrackingDomainExists,
		ErrorCodeTrackingDomainLimit, ErrorCodeTrackingHostIsSendingDomain, ErrorCodeTrackingHostNotVerified,
		ErrorCodeTrackingHostTaken, ErrorCodeTrackingNotConfirmed, ErrorCodeTrackingUnavailable,
		ErrorCodeUnauthorized, ErrorCodeUnsubscribeLocked, ErrorCodeUnsubscribePlaceholderMissing,
		ErrorCodeUnverifiedDomainLimit, ErrorCodeWebhookExists, ErrorCodeWebhookLimit,
		ErrorCodeWrongTokenKind, ErrorCodeConnectionFailed, ErrorCodeTimeout, ErrorCodeUnexpectedResponse,
		ErrorCodeInvalidSignature, ErrorCodeStaleSignature:
		return string(code)
	}

	return "unknown"
}
