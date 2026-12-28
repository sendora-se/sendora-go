package sendora

import (
	"fmt"
	"log/slog"
)

// Client calls the API with a server key, the sk_ key that works inside its
// one server. An [AccountClient] manages the account: its servers and their
// keys, its domains and its erasures.
//
// A Client is safe for use by many goroutines at once. Every client that
// the SDK makes shares one transport and its connections, unless given a
// client of the program's own through [WithHTTPClient]. So a program that
// makes a client per server opens no more connections than one client
// would. Idle connections close by themselves.
//
// A key whose access is [TokenAccessSendOnly] works for the calls of
// [EmailResource], [BroadcastsResource.Send] and [ThisServerResource.Get].
// Every other call fails with [ErrorCodeSendOnlyKey].
//
// Make one with [NewClient] or [NewClientFromEnv]. A Client that neither
// made has no resources, and calling one panics.
type Client struct {
	// Email sends messages, one at a time or up to 100 at once.
	Email *EmailResource
	// Broadcasts sends, follows and cancels broadcasts: one message to many,
	// on a broadcast stream of the key's server.
	Broadcasts *BroadcastsResource
	// Messages reads the message log of the key's server.
	Messages *MessagesResource
	// Inbound searches and reads the mail that the key's server received,
	// and downloads a message as it came and its attachments.
	Inbound *InboundResource
	// InboundDomains claims, checks and removes the domains of the
	// customer's own that the key's server receives on.
	InboundDomains *InboundDomainsResource
	// Server reads the server that the key belongs to.
	Server *ThisServerResource
	// Streams adds, reads, renames and archives the streams of the key's
	// server.
	Streams *StreamsResource
	// Suppressions reads and lifts the suppression lists of the key's
	// server.
	Suppressions *SuppressionsResource
	// TrackingOptOuts reads and changes the list of addresses that the key's
	// server never tracks.
	TrackingOptOuts *TrackingOptOutsResource
	// Tokens reads the keys of the key's own server.
	Tokens *TokensResource
	// Webhooks registers the webhooks of the key's server, reads their
	// deliveries and rolls their signing secrets.
	Webhooks *WebhooksResource

	// A printer that reads fields by reflection, as testify's diffs do,
	// reaches no value that a closure holds: not the key, and not the
	// connections, whose buffers hold it once a call has gone.
	key      func() string
	settings func() settings
}

// NewClient returns a client that calls the API with token, a server key,
// and the options given. It reads no SENDORA_ variable, so a client set up
// in code goes where its code says. Its calls take a proxy from
// HTTPS_PROXY, HTTP_PROXY and NO_PROXY, as Go's own client does, but never
// for localhost or a loopback address.
//
// ASCII whitespace around the key is stripped. NewClient fails with an
// error that wraps [ErrInvalidArgument] when the key is then empty, or holds
// a character outside A-Z, a-z, 0-9, _ and -, and when an option fails. The
// error names the parameter or the option, never the key.
//
// A program built for GOOS=js runs in a browser, where anyone can read the
// key it holds, so there NewClient always fails. WASI is a server's target,
// where it works.
func NewClient(token string, options ...Option) (*Client, error) {
	return newClient(token, options)
}

// NewClientFromEnv returns a client that calls the API with the server key
// in SENDORA_API_TOKEN, at the base URL in SENDORA_BASE_URL, if set, and
// with the options given. An empty variable counts as unset, an option wins
// over the variable, and the key and the base URL follow the rules of
// [NewClient] and [WithBaseURL].
func NewClientFromEnv(options ...Option) (*Client, error) {
	return newClientFromEnv(options)
}

// With returns a copy of the client with the options applied, or nil and
// the error of the first that fails, as [NewClient] does. The copy has
// resources of its own, and shares the key and whatever the options leave
// alone:
//
//	once, err := client.With(sendora.WithMaxRetries(0))
func (client Client) With(options ...Option) (*Client, error) {
	chosen, err := client.settings().with(options)
	if err != nil {
		return nil, err
	}

	return clientOf(client.key(), chosen), nil
}

// Format prints the client's type and its base URL, never its key, under
// every verb.
func (client Client) Format(state fmt.State, verb rune) {
	client.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (client Client) LogValue() slog.Value {
	return client.shown().logValue()
}

// A Client that no constructor made has no settings.
func (client Client) shown() shown {
	if client.settings == nil {
		return shown{typeName: "Client"}
	}

	return shown{typeName: "Client", named: []namedValue{valueOf("BaseURL", client.settings().baseURL)}}
}

func (client Client) calls() caller {
	return callerOf(client.key, client.settings())
}

func clientOf(key string, chosen settings) *Client {
	if chosen.baseURL == "" {
		chosen.baseURL, chosen.host = defaultBaseURL, defaultHost
	}

	client := &Client{key: func() string { return key }, settings: func() settings { return chosen }}
	client.Email = &EmailResource{calls: client.calls}
	client.Broadcasts = &BroadcastsResource{calls: client.calls}
	client.Messages = &MessagesResource{calls: client.calls}
	client.Inbound = &InboundResource{calls: client.calls}
	client.InboundDomains = &InboundDomainsResource{calls: client.calls}
	client.Server = &ThisServerResource{calls: client.calls}
	client.Streams = &StreamsResource{calls: client.calls}
	client.Suppressions = &SuppressionsResource{calls: client.calls}
	client.TrackingOptOuts = &TrackingOptOutsResource{calls: client.calls}
	client.Tokens = &TokensResource{calls: client.calls}
	client.Webhooks = &WebhooksResource{calls: client.calls}

	return client
}
