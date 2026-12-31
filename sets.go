package sendora

// AcceptedEmailStatus says where a message stands once the API has accepted
// it. A status newer than this release comes through as the API sent it, so
// give a switch over one a default.
type AcceptedEmailStatus string

// AcceptedEmailStatusAccepted means that Sendora has the message and will
// deliver it.
const AcceptedEmailStatusAccepted AcceptedEmailStatus = "accepted"

// MessageStatus says whether Sendora's mail server has a message. Each
// recipient's own status says what became of it. A status newer than this
// release comes through as the API sent it, so give a switch over one a
// default.
type MessageStatus string

const (
	// MessageStatusAccepted means that Sendora has stored the message, and
	// its mail server does not have it yet.
	MessageStatusAccepted MessageStatus = "accepted"
	// MessageStatusInjected means that Sendora's mail server has the message.
	MessageStatusInjected MessageStatus = "injected"
	// MessageStatusFailed means that the message never reached Sendora's mail
	// server, or that a cancel of its broadcast stopped it.
	MessageStatusFailed MessageStatus = "failed"
)

// RecipientKind says which field of a message named a recipient. A kind
// newer than this release comes through as the API sent it, so give a switch
// over one a default.
type RecipientKind string

const (
	// RecipientKindTo means that the recipient was in To.
	RecipientKindTo RecipientKind = "to"
	// RecipientKindCc means that the recipient was in Cc, which every
	// recipient sees.
	RecipientKindCc RecipientKind = "cc"
	// RecipientKindBcc means that the recipient was in Bcc, hidden from the
	// others.
	RecipientKindBcc RecipientKind = "bcc"
)

// RecipientStatus says what became of a message for one recipient. A status
// only moves forward, but a bounce report that arrives later turns
// RecipientStatusDelivered into RecipientStatusBounced. A status newer than
// this release comes through as the API sent it, so give a switch over one a
// default.
type RecipientStatus string

const (
	// RecipientStatusQueued means that the receiver has not answered yet.
	RecipientStatusQueued RecipientStatus = "queued"
	// RecipientStatusDelivered means that the receiver accepted the message.
	RecipientStatusDelivered RecipientStatus = "delivered"
	// RecipientStatusDeferred means that the message waits, and that Sendora
	// tries again on its own. The last event says why.
	RecipientStatusDeferred RecipientStatus = "deferred"
	// RecipientStatusBounced means that the receiver refused the message, that
	// a bounce report came by mail, or that Sendora gave up on the message, as
	// when it found no mail server for the domain or a fault at Sendora kept
	// the message from leaving (SendoraFailure).
	RecipientStatusBounced RecipientStatus = "bounced"
	// RecipientStatusExpired means that the message still waited after three
	// days, so Sendora gave up.
	RecipientStatusExpired RecipientStatus = "expired"
)

// TrackingSkipped says why tracking stayed out of at least one copy of a
// message. Each recipient's Tracked says whether its copy was tracked. A
// reason newer than this release comes through as the API sent it, so give a
// switch over one a default.
type TrackingSkipped string

const (
	// TrackingSkippedNoTrackingDomain means that the sender's domain had no
	// working tracking domain.
	TrackingSkippedNoTrackingDomain TrackingSkipped = "no_tracking_domain"
	// TrackingSkippedGmailClipping means that tracked links would have taken
	// the HTML past where Gmail clips it, so the links stayed as written.
	TrackingSkippedGmailClipping TrackingSkipped = "gmail_clipping"
)

// TimelineEventType says what one event on a message's timeline records. A
// type newer than this release comes through as the API sent it, so give a
// switch over one a default.
type TimelineEventType string

const (
	// TimelineEventTypeReception means that Sendora's mail server took the
	// message.
	TimelineEventTypeReception TimelineEventType = "Reception"
	// TimelineEventTypeDelivery means that the receiver accepted the message.
	TimelineEventTypeDelivery TimelineEventType = "Delivery"
	// TimelineEventTypeBounce means that the receiver refused the message, or
	// that Sendora gave up on it.
	TimelineEventTypeBounce TimelineEventType = "Bounce"
	// TimelineEventTypeTransientFailure means that the message waits for
	// another try, as when the receiver asked for that or its server did not
	// answer.
	TimelineEventTypeTransientFailure TimelineEventType = "TransientFailure"
	// TimelineEventTypeExpiration means that the message still waited after
	// three days, so Sendora gave up.
	TimelineEventTypeExpiration TimelineEventType = "Expiration"
	// TimelineEventTypeAdminBounce means that Sendora stopped the message in
	// its mail server.
	TimelineEventTypeAdminBounce TimelineEventType = "AdminBounce"
	// TimelineEventTypeOOB means that a bounce report arrived later by mail.
	TimelineEventTypeOOB TimelineEventType = "OOB"
	// TimelineEventTypeFeedback means that the receiver sent a report, such
	// as a spam complaint. The event's Details gives its kind.
	TimelineEventTypeFeedback TimelineEventType = "Feedback"
	// TimelineEventTypeAdminRebind means that Sendora rerouted the message in
	// its mail server.
	TimelineEventTypeAdminRebind TimelineEventType = "AdminRebind"
	// TimelineEventTypeDeferredInjectionRebind means that Sendora's mail
	// server rerouted the message as it took it.
	TimelineEventTypeDeferredInjectionRebind TimelineEventType = "DeferredInjectionRebind"
	// TimelineEventTypeRejection means that Sendora's mail server refused the
	// message.
	TimelineEventTypeRejection TimelineEventType = "Rejection"
	// TimelineEventTypeDelayed means that the message waits for its turn.
	TimelineEventTypeDelayed TimelineEventType = "Delayed"
	// TimelineEventTypeOpen means that a tracked copy's pixel loaded.
	TimelineEventTypeOpen TimelineEventType = "Open"
	// TimelineEventTypeClick means that a tracked link was followed.
	TimelineEventTypeClick TimelineEventType = "Click"
)

// TrackingAutomated says whether a machine rather than a person opened a
// message or followed a link. It is a judgement, not a fact. A value newer
// than this release comes through as the API sent it, so give a switch over
// one a default.
type TrackingAutomated string

const (
	// TrackingAutomatedLikely means likely a machine, such as a mail
	// gateway's scanner.
	TrackingAutomatedLikely TrackingAutomated = "likely"
	// TrackingAutomatedUnlikely means likely a person.
	TrackingAutomatedUnlikely TrackingAutomated = "unlikely"
	// TrackingAutomatedUnknown means that nobody can tell, as with Apple's
	// privacy protection, which fetches every image.
	TrackingAutomatedUnknown TrackingAutomated = "unknown"
)

// TrackingAgent is the proxy or machine that an open or a click came
// through. An agent newer than this release comes through as the API sent
// it, so give a switch over one a default.
type TrackingAgent string

const (
	// TrackingAgentApplePrivacy is Apple's Mail Privacy Protection.
	TrackingAgentApplePrivacy TrackingAgent = "apple_privacy"
	// TrackingAgentGmailPrefetch is Gmail fetching images before anyone opens
	// the message.
	TrackingAgentGmailPrefetch TrackingAgent = "gmail_prefetch"
	// TrackingAgentGmailProxy is Gmail's image proxy.
	TrackingAgentGmailProxy TrackingAgent = "gmail_proxy"
	// TrackingAgentYahooProxy is Yahoo's image proxy.
	TrackingAgentYahooProxy TrackingAgent = "yahoo_proxy"
	// TrackingAgentOutlookPrefetch is Outlook fetching images before anyone
	// opens the message.
	TrackingAgentOutlookPrefetch TrackingAgent = "outlook_prefetch"
	// TrackingAgentProtonProxy is Proton Mail's image proxy.
	TrackingAgentProtonProxy TrackingAgent = "proton_proxy"
	// TrackingAgentScanner is a security scanner, such as a mail gateway's.
	TrackingAgentScanner TrackingAgent = "scanner"
	// TrackingAgentCrawler is a crawler or another program.
	TrackingAgentCrawler TrackingAgent = "crawler"
)

// TrackingReason says why an open or a click was labelled a machine's. A
// reason newer than this release comes through as the API sent it, so look
// for the reasons that a program knows rather than expecting each one.
type TrackingReason string

const (
	// TrackingReasonPrivacyProxy means that it came through a privacy proxy,
	// which fetches whether or not anyone reads.
	TrackingReasonPrivacyProxy TrackingReason = "privacy_proxy"
	// TrackingReasonPrefetchSignature means that it looked like a mail
	// provider fetching ahead of the reader.
	TrackingReasonPrefetchSignature TrackingReason = "prefetch_signature"
	// TrackingReasonDeliveryTiming means that it came too soon after delivery
	// for a person.
	TrackingReasonDeliveryTiming TrackingReason = "delivery_timing"
	// TrackingReasonLinkBurst means that many links were followed at once.
	TrackingReasonLinkBurst TrackingReason = "link_burst"
	// TrackingReasonScannerNetwork means that it came from a network that
	// security scanners use.
	TrackingReasonScannerNetwork TrackingReason = "scanner_network"
	// TrackingReasonBotUserAgent means that the program named itself a bot.
	TrackingReasonBotUserAgent TrackingReason = "bot_user_agent"
	// TrackingReasonManyNetworks means that the same copy was opened from
	// many networks.
	TrackingReasonManyNetworks TrackingReason = "many_networks"
)

// TrackingClient is the mail program that an open or a click came from. A
// client newer than this release comes through as the API sent it, so give a
// switch over one a default.
type TrackingClient string

const (
	// TrackingClientAppleMail is Apple Mail.
	TrackingClientAppleMail TrackingClient = "apple_mail"
	// TrackingClientGmail is Gmail.
	TrackingClientGmail TrackingClient = "gmail"
	// TrackingClientOutlook is Outlook.
	TrackingClientOutlook TrackingClient = "outlook"
	// TrackingClientYahoo is Yahoo Mail.
	TrackingClientYahoo TrackingClient = "yahoo"
	// TrackingClientThunderbird is Thunderbird.
	TrackingClientThunderbird TrackingClient = "thunderbird"
	// TrackingClientProton is Proton Mail.
	TrackingClientProton TrackingClient = "proton"
	// TrackingClientBrowser is a web browser.
	TrackingClientBrowser TrackingClient = "browser"
	// TrackingClientOther is another program.
	TrackingClientOther TrackingClient = "other"
)

// TrackingDevice is the kind of device that an open or a click came from. A
// kind newer than this release comes through as the API sent it, so give a
// switch over one a default.
type TrackingDevice string

const (
	// TrackingDeviceDesktop is a desktop or laptop computer.
	TrackingDeviceDesktop TrackingDevice = "desktop"
	// TrackingDeviceMobile is a phone.
	TrackingDeviceMobile TrackingDevice = "mobile"
	// TrackingDeviceTablet is a tablet.
	TrackingDeviceTablet TrackingDevice = "tablet"
)

// TrackingOptOutSource says how an address came onto the list of addresses
// that a server never tracks. A source newer than this release comes
// through as the API sent it, so give a switch over one a default.
type TrackingOptOutSource string

const (
	// TrackingOptOutSourceManual means that someone at the account added the
	// address, through the API or the dashboard.
	TrackingOptOutSourceManual TrackingOptOutSource = "manual"
	// TrackingOptOutSourceRecipient means that the recipient asked not to be
	// tracked, so take the address off the list only after their new
	// consent.
	TrackingOptOutSourceRecipient TrackingOptOutSource = "recipient"
)

// UnsubscribeSource says how a recipient unsubscribed from a broadcast
// stream. A source newer than this release comes through as the API sent
// it, so give a switch over one a default.
type UnsubscribeSource string

const (
	// UnsubscribeSourceLink means that the recipient pressed the button on
	// the page that the message's link opened.
	UnsubscribeSourceLink UnsubscribeSource = "link"
	// UnsubscribeSourceOneClick means that the recipient's mail program
	// asked, through its own button for the message's one-click header.
	UnsubscribeSourceOneClick UnsubscribeSource = "one_click"
)

// LimitScope says whose limit or cap it is. A scope newer than this release
// comes through as the API sent it, so give a switch over one a default.
type LimitScope string

const (
	// LimitScopeAccount is the account's limit or cap, which its live
	// servers share.
	LimitScopeAccount LimitScope = "account"
	// LimitScopeServer is the server's own limit or cap.
	LimitScopeServer LimitScope = "server"
	// LimitScopeTest is the cap that the account's test servers share.
	LimitScopeTest LimitScope = "test"
)

// LimitPeriod says what a server's limit counts over. A period newer than
// this release comes through as the API sent it, so give a switch over one
// a default.
type LimitPeriod string

const (
	// LimitPeriodMinute is the minute in UTC.
	LimitPeriodMinute LimitPeriod = "minute"
	// LimitPeriodDay is the calendar day in UTC.
	LimitPeriodDay LimitPeriod = "day"
	// LimitPeriodMonth is the month. A paying account's live server counts
	// it from the day and time of the first payment, and every other server
	// counts the calendar month in UTC.
	LimitPeriodMonth LimitPeriod = "month"
)

// SuppressionReason says why an address is on a stream's suppression list.
// A reason newer than this release comes through as the API sent it, so
// give a switch over one a default.
type SuppressionReason string

const (
	// SuppressionReasonHardBounce means that a receiver refused the address
	// for good, for instance because the mailbox does not exist.
	SuppressionReasonHardBounce SuppressionReason = "hard_bounce"
	// SuppressionReasonSpamComplaint means that the recipient reported a
	// message as spam. Only Sendora's support lifts it.
	SuppressionReasonSpamComplaint SuppressionReason = "spam_complaint"
	// SuppressionReasonManual means that someone at the account added the
	// address in the dashboard.
	SuppressionReasonManual SuppressionReason = "manual"
	// SuppressionReasonUnsubscribe means that the recipient unsubscribed
	// from a broadcast stream. Only Sendora's support lifts it.
	SuppressionReasonUnsubscribe SuppressionReason = "unsubscribe"
)

// StreamKind says what a stream carries. A kind newer than this release
// comes through as the API sent it, so give a switch over one a default.
type StreamKind string

const (
	// StreamKindTransactional carries mail that its recipient expects, such
	// as a receipt or a sign-in link.
	StreamKindTransactional StreamKind = "transactional"
	// StreamKindBroadcast carries mail to many, such as a newsletter, with
	// each recipient's own unsubscribe link.
	StreamKindBroadcast StreamKind = "broadcast"
	// StreamKindInbound carries the mail that the server receives at the
	// stream's address.
	StreamKindInbound StreamKind = "inbound"
)

// AcceptedBroadcastStatus says where a broadcast stands once the API has
// stored it. A status newer than this release comes through as the API sent
// it, so give a switch over one a default.
type AcceptedBroadcastStatus string

// AcceptedBroadcastStatusAccepted means that Sendora has the broadcast and
// will send its messages.
const AcceptedBroadcastStatusAccepted AcceptedBroadcastStatus = "accepted"

// BroadcastStatus says how far a broadcast has come. A status newer than
// this release comes through as the API sent it, so give a switch over one a
// default.
type BroadcastStatus string

const (
	// BroadcastStatusAccepted means that no message of the broadcast is handed
	// to the mail server yet.
	BroadcastStatusAccepted BroadcastStatus = "accepted"
	// BroadcastStatusProcessing means that the broadcast's messages are being
	// handed to the mail server.
	BroadcastStatusProcessing BroadcastStatus = "processing"
	// BroadcastStatusCompleted means that every message of the broadcast is
	// handed over or has failed.
	BroadcastStatusCompleted BroadcastStatus = "completed"
	// BroadcastStatusCancelled means that the broadcast was cancelled, and
	// the messages that had not left Sendora by then count as failed.
	BroadcastStatusCancelled BroadcastStatus = "cancelled"
)

// ServerMode says whether a server delivers, which is fixed when the server
// is made. A mode newer than this release comes through as the API sent it,
// so give a switch over one a default.
type ServerMode string

const (
	// ServerModeLive means that the server delivers its mail.
	ServerModeLive ServerMode = "live"
	// ServerModeTest means that the server takes mail through everything but
	// delivery, so nothing that it sends reaches a recipient. Its keys start
	// sk_test_.
	ServerModeTest ServerMode = "test"
)

// SendsFrom says whether a server sends from every verified domain of the
// account, or is locked to some of them. A value newer than this release
// comes through as the API sent it, so give a switch over one a default.
type SendsFrom string

const (
	// SendsFromAllDomains means that the server sends from every verified
	// domain of the account.
	SendsFromAllDomains SendsFrom = "all_domains"
	// SendsFromChosenDomains means that the server is locked: it sends only
	// from the domains chosen for it.
	SendsFromChosenDomains SendsFrom = "chosen_domains"
)

// TokenAccess says what a server key may do: everything inside its server,
// or only send. A key's access never changes. A value newer than this release
// comes through as the API sent it, so give a switch over one a default.
type TokenAccess string

const (
	// TokenAccessFull means that the key does everything inside its server.
	TokenAccessFull TokenAccess = "full"
	// TokenAccessSendOnly means that the key sends, over the API or SMTP, and
	// reads its own server. It works for the calls of [EmailResource],
	// [BroadcastsResource.Send] and [ThisServerResource.Get], and every other
	// call fails with [ErrorCodeSendOnlyKey].
	TokenAccessSendOnly TokenAccess = "send_only"
)

// WebhookEventName names an event that a webhook takes: one that a webhook
// lists, or the one that a delivery carries. A name newer than this release
// comes through as the API sent it, so give a switch over one a default.
type WebhookEventName string

const (
	// WebhookEventNameDelivered means that a receiver accepted a message for
	// its recipient.
	WebhookEventNameDelivered WebhookEventName = "delivered"
	// WebhookEventNameBounced means that a message bounced.
	WebhookEventNameBounced WebhookEventName = "bounced"
	// WebhookEventNameDeferred means that a message waits, and that Sendora
	// tries again on its own. Several may follow.
	WebhookEventNameDeferred WebhookEventName = "deferred"
	// WebhookEventNameSpamComplaint means that a recipient reported a message
	// as spam.
	WebhookEventNameSpamComplaint WebhookEventName = "spam_complaint"
	// WebhookEventNameUnsubscribed means that a recipient unsubscribed from a
	// broadcast stream.
	WebhookEventNameUnsubscribed WebhookEventName = "unsubscribed"
	// WebhookEventNameOpened means that a tracked copy of a message was
	// opened. A webhook takes it only when it lists it.
	WebhookEventNameOpened WebhookEventName = "opened"
	// WebhookEventNameClicked means that a tracked link was followed. A
	// webhook takes it only when it lists it.
	WebhookEventNameClicked WebhookEventName = "clicked"
	// WebhookEventNameTrackingOptedOut means that a recipient asked not to be
	// tracked.
	WebhookEventNameTrackingOptedOut WebhookEventName = "tracking_opted_out"
	// WebhookEventNameCapWarning means that the month's sends have nearly
	// used the monthly cap.
	WebhookEventNameCapWarning WebhookEventName = "cap_warning"
	// WebhookEventNameCapReached means that the monthly cap is used up, so
	// sends are refused.
	WebhookEventNameCapReached WebhookEventName = "cap_reached"
	// WebhookEventNameInbound means that a message was received on an
	// inbound stream.
	WebhookEventNameInbound WebhookEventName = "inbound"
	// WebhookEventNameInboundCapWarning means that the month's received mail
	// nears its monthly cap.
	WebhookEventNameInboundCapWarning WebhookEventName = "inbound_cap_warning"
	// WebhookEventNameInboundCapReached means that the month's received mail
	// reached its monthly cap.
	WebhookEventNameInboundCapReached WebhookEventName = "inbound_cap_reached"
)

// InboundContent says how a webhook's inbound event carries a received
// message. A value newer than this release comes through as the API sent
// it, so give a switch over one a default.
type InboundContent string

const (
	// InboundContentFull means that the event carries the parsed message
	// itself.
	InboundContentFull InboundContent = "full"
	// InboundContentReference means that the event carries the message's ids
	// and sizes alone, for the program to fetch the message by.
	InboundContentReference InboundContent = "reference"
)

// ContentOmitted says what an inbound event left out of a received
// message's content. A value newer than this release comes through as the
// API sent it, so give a switch over one a default.
type ContentOmitted string

const (
	// ContentOmittedTooLarge means that the plain-text body was over 1 MiB,
	// or the HTML body over 2 MiB, so it is nil. [InboundResource.Get] reads
	// it whole.
	ContentOmittedTooLarge ContentOmitted = "too_large"
	// ContentOmittedExpired means that the message's content is gone, since
	// the stream's content window has passed or an erasure took it, so the
	// reference is all that remains and every other field of the content is
	// nil or empty.
	ContentOmittedExpired ContentOmitted = "expired"
)

// DeliveryStatus says where a delivery to a webhook stands. A status newer
// than this release comes through as the API sent it, so give a switch over
// one a default.
type DeliveryStatus string

const (
	// DeliveryStatusPending means that the delivery waits for its next
	// attempt.
	DeliveryStatusPending DeliveryStatus = "pending"
	// DeliveryStatusDelivered means that the endpoint took the event.
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	// DeliveryStatusDead means that Sendora gave up on the delivery after its
	// last attempt. [WebhooksResource.Replay] queues it again.
	DeliveryStatusDead DeliveryStatus = "dead"
)

// SPFVerdict is what SPF found for a received message, for the address in
// MAIL FROM or for the name that the sending server gave in HELO. A verdict
// newer than this release comes through as the API sent it, so give a
// switch over one a default.
type SPFVerdict string

const (
	// SPFVerdictPass means that the domain lets the sending server send for
	// it.
	SPFVerdictPass SPFVerdict = "pass"
	// SPFVerdictFail means that the domain says the sending server may not
	// send for it.
	SPFVerdictFail SPFVerdict = "fail"
	// SPFVerdictSoftfail means that the domain says the sending server likely
	// may not send for it, without asking for the message to be refused.
	SPFVerdictSoftfail SPFVerdict = "softfail"
	// SPFVerdictNeutral means that the domain says nothing either way about
	// the sending server.
	SPFVerdictNeutral SPFVerdict = "neutral"
	// SPFVerdictNone means that the domain publishes no SPF record.
	SPFVerdictNone SPFVerdict = "none"
	// SPFVerdictTemperror means that a lookup failed for the moment, such as
	// a DNS timeout.
	SPFVerdictTemperror SPFVerdict = "temperror"
	// SPFVerdictPermerror means that the domain's SPF record cannot be read.
	SPFVerdictPermerror SPFVerdict = "permerror"
	// SPFVerdictUnchecked means that the checks have not run yet.
	SPFVerdictUnchecked SPFVerdict = "unchecked"
)

// AuthVerdict is what DKIM or DMARC found for a received message. A verdict
// newer than this release comes through as the API sent it, so give a
// switch over one a default.
type AuthVerdict string

const (
	// AuthVerdictPass means that a DKIM signature verified, or that the
	// message passed the DMARC policy of its From header's domain.
	AuthVerdictPass AuthVerdict = "pass"
	// AuthVerdictFail means that no DKIM signature verified, or that the
	// message failed DMARC.
	AuthVerdictFail AuthVerdict = "fail"
	// AuthVerdictNone means that the message had no DKIM signature, or that
	// its From header's domain publishes no DMARC policy.
	AuthVerdictNone AuthVerdict = "none"
	// AuthVerdictTemperror means that a lookup failed for the moment, such as
	// a DNS timeout.
	AuthVerdictTemperror AuthVerdict = "temperror"
	// AuthVerdictPermerror means that a signature, a key or a policy cannot
	// be read.
	AuthVerdictPermerror AuthVerdict = "permerror"
	// AuthVerdictUnchecked means that the checks have not run yet.
	AuthVerdictUnchecked AuthVerdict = "unchecked"
)

// DMARCPolicy is what the domain of a received message's From header asks a
// receiver to do with its mail that fails DMARC. A policy newer than this
// release comes through as the API sent it, so give a switch over one a
// default.
type DMARCPolicy string

const (
	// DMARCPolicyNone asks for nothing but reports.
	DMARCPolicyNone DMARCPolicy = "none"
	// DMARCPolicyQuarantine asks for the mail to be treated as suspect, such
	// as by putting it in a spam folder.
	DMARCPolicyQuarantine DMARCPolicy = "quarantine"
	// DMARCPolicyReject asks for the mail to be refused.
	DMARCPolicyReject DMARCPolicy = "reject"
)

// ARCVerdict is what ARC found for a received message: whether the seals
// that the servers which forwarded it added hold. A verdict newer than this
// release comes through as the API sent it, so give a switch over one a
// default.
type ARCVerdict string

const (
	// ARCVerdictNone means that the message carried no ARC seal.
	ARCVerdictNone ARCVerdict = "none"
	// ARCVerdictPass means that every seal holds.
	ARCVerdictPass ARCVerdict = "pass"
	// ARCVerdictFail means that a seal is broken.
	ARCVerdictFail ARCVerdict = "fail"
	// ARCVerdictUnchecked means that the checks have not run yet.
	ARCVerdictUnchecked ARCVerdict = "unchecked"
)

// MXRecordType is the type of an MX record that a domain needs. A type newer
// than this release comes through as the API sent it.
type MXRecordType string

// MXRecordTypeMX is an MX record, which names where a domain's mail goes.
const MXRecordTypeMX MXRecordType = "MX"

// TXTRecordType is the type of a TXT record that a domain needs. A type
// newer than this release comes through as the API sent it.
type TXTRecordType string

// TXTRecordTypeTXT is a TXT record, which holds text.
const TXTRecordTypeTXT TXTRecordType = "TXT"

// RecordCheck says what a lookup of one of a domain's DNS records found. A
// result newer than this release comes through as the API sent it, so give
// a switch over one a default.
type RecordCheck string

const (
	// RecordCheckOk means that the record is in place, as it should be.
	RecordCheckOk RecordCheck = "ok"
	// RecordCheckMissing means that the lookup found no such record.
	RecordCheckMissing RecordCheck = "missing"
	// RecordCheckMismatch means that the lookup found the record with
	// another value.
	RecordCheckMismatch RecordCheck = "mismatch"
	// RecordCheckDNSError means that the lookup itself failed, such as on a
	// timeout or a DNSSEC problem, so the record may yet be in place.
	RecordCheckDNSError RecordCheck = "dns_error"
)

// CNAMERecordType is the type of a CNAME record that a sending domain needs.
// A type newer than this release comes through as the API sent it.
type CNAMERecordType string

// CNAMERecordTypeCNAME is a CNAME record, which points one name at another.
const CNAMERecordTypeCNAME CNAMERecordType = "CNAME"

// TrackingDomainState says where a tracking domain stands. A state newer
// than this release comes through as the API sent it, so give a switch over
// one a default.
type TrackingDomainState string

const (
	// TrackingDomainStatePending means that the records have not been right
	// yet, and the host goes at its ExpiresAt.
	TrackingDomainStatePending TrackingDomainState = "pending"
	// TrackingDomainStateWaitingForCertificate means that the records are
	// right, and the host's certificate does not work yet.
	TrackingDomainStateWaitingForCertificate TrackingDomainState = "waiting_for_certificate"
	// TrackingDomainStateReady means that new mail from the sending domain
	// uses the host.
	TrackingDomainStateReady TrackingDomainState = "ready"
	// TrackingDomainStateFailing means that a check found the records wrong.
	// A host that was ready stays in use until 24 hours after its
	// FailingSince.
	TrackingDomainStateFailing TrackingDomainState = "failing"
	// TrackingDomainStateStopped means that those 24 hours have passed, and
	// new mail no longer uses the host.
	TrackingDomainStateStopped TrackingDomainState = "stopped"
	// TrackingDomainStateSendingDomainLost means that the sending domain is
	// deleted or has lost its verification, so new mail does not use the
	// host.
	TrackingDomainStateSendingDomainLost TrackingDomainState = "sending_domain_lost"
)

// TrackingCNAMERecordType is the type of the CNAME record that a tracking
// domain needs. A type newer than this release comes through as the API sent
// it.
type TrackingCNAMERecordType string

// TrackingCNAMERecordTypeCNAME is a CNAME record, which points one name at
// another.
const TrackingCNAMERecordTypeCNAME TrackingCNAMERecordType = "CNAME"

// TrackingCNAMECheck says what the last lookup of a tracking domain's CNAME
// record found. A result newer than this release comes through as the API
// sent it, so give a switch over one a default.
type TrackingCNAMECheck string

const (
	// TrackingCNAMECheckOk means that the chain of CNAME records ends at
	// Sendora's tracking host, and the host has the same addresses.
	TrackingCNAMECheckOk TrackingCNAMECheck = "ok"
	// TrackingCNAMECheckMissing means that the name answers nothing.
	TrackingCNAMECheckMissing TrackingCNAMECheck = "missing"
	// TrackingCNAMECheckMismatch means that the name points elsewhere,
	// through another CNAME record or an A record.
	TrackingCNAMECheckMismatch TrackingCNAMECheck = "mismatch"
	// TrackingCNAMECheckProxied means that a proxy answers in front of the
	// name, such as Cloudflare's, which must be switched off for the record.
	TrackingCNAMECheckProxied TrackingCNAMECheck = "proxied"
	// TrackingCNAMECheckDNSError means that the resolver got no trustworthy
	// answer, which changes nothing.
	TrackingCNAMECheckDNSError TrackingCNAMECheck = "dns_error"
)

// TrackingCAACheck says what the last lookup of the CAA records found on a
// tracking domain's host, or on its nearest parent that has any: whether
// they let Let's Encrypt issue the host's certificate. A result newer than
// this release comes through as the API sent it, so give a switch over one
// a default.
type TrackingCAACheck string

const (
	// TrackingCAACheckOk means that there are no CAA records, or that they
	// allow Let's Encrypt.
	TrackingCAACheckOk TrackingCAACheck = "ok"
	// TrackingCAACheckNoLetsEncrypt means that the records do not allow Let's
	// Encrypt.
	TrackingCAACheckNoLetsEncrypt TrackingCAACheck = "no_lets_encrypt"
	// TrackingCAACheckOtherAccount means that the records allow only another
	// account at Let's Encrypt.
	TrackingCAACheckOtherAccount TrackingCAACheck = "other_account"
	// TrackingCAACheckNoHTTP01 means that the records do not allow the
	// validation method http-01.
	TrackingCAACheckNoHTTP01 TrackingCAACheck = "no_http_01"
	// TrackingCAACheckDNSError means that the resolver got no trustworthy
	// answer, which changes nothing.
	TrackingCAACheckDNSError TrackingCAACheck = "dns_error"
)

// TrackingCAARecordType is the type of the CAA record that lets a tracking
// domain's certificate be issued. A type newer than this release comes
// through as the API sent it.
type TrackingCAARecordType string

// TrackingCAARecordTypeCAA is a CAA record, which names who may issue the
// certificates of a name.
const TrackingCAARecordTypeCAA TrackingCAARecordType = "CAA"

// ErasureStatus says whether Sendora has erased the person of an erasure
// yet. A status newer than this release comes through as the API sent it, so
// give a switch over one a default.
type ErasureStatus string

const (
	// ErasureStatusPending means that Sendora has not erased the person yet.
	ErasureStatusPending ErasureStatus = "pending"
	// ErasureStatusDone means that Sendora has erased the person, and the
	// erasure gives the outcome.
	ErasureStatusDone ErasureStatus = "done"
)
