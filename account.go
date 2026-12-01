package sendora

import (
	"fmt"
	"log/slog"
)

// AccountClient calls the API with an account key, the ak_ key that manages
// the account: its servers and each server's keys, the domains that it sends
// from, and its erasures. An account key sends no mail, and a [Client] takes
// a server's key for that.
//
// An AccountClient is safe for use by many goroutines at once. It shares
// the SDK's one transport and its connections with every other client that
// the SDK makes, unless given a client of the program's own through
// [WithHTTPClient].
//
// Make one with [NewAccountClient] or [NewAccountClientFromEnv]. An
// AccountClient that neither made has no resources, and calling one panics.
type AccountClient struct {
	// Servers creates, reads, renames and deletes the account's servers, and
	// through its Tokens, each server's keys.
	Servers *ServersResource
	// Domains adds, checks and removes the domains that every server of the
	// account sends from.
	Domains *DomainsResource
	// TrackingDomains adds, checks and removes the hosts that tracked links
	// and the open pixel use.
	TrackingDomains *TrackingDomainsResource
	// Erasures erases a person's data from every server of the account.
	Erasures *ErasuresResource

	// A printer that reads fields by reflection, as testify's diffs do,
	// reaches no value that a closure holds: not the key, and not the
	// connections, whose buffers hold it once a call has gone.
	key      func() string
	settings func() settings
}

// NewAccountClient returns a client that calls the API with token, an
// account key, and the options given. It reads no SENDORA_ variable, and
// takes the key and the options under the rules of [NewClient]. On GOOS=js
// it always fails, as [NewClient] does.
func NewAccountClient(token string, options ...Option) (*AccountClient, error) {
	return newAccountClient(token, options)
}

// NewAccountClientFromEnv returns a client that calls the API with the
// account key in SENDORA_ACCOUNT_TOKEN, at the base URL in SENDORA_BASE_URL,
// if set, and with the options given. An empty variable counts as unset, an
// option wins over the variable, and the key and the base URL follow the
// rules of [NewClient] and [WithBaseURL].
func NewAccountClientFromEnv(options ...Option) (*AccountClient, error) {
	return newAccountClientFromEnv(options)
}

// With returns a copy of the client with the options applied, or nil and
// the error of the first that fails, as [NewAccountClient] does. The copy
// has resources of its own, and shares the key and whatever the options
// leave alone:
//
//	once, err := account.With(sendora.WithMaxRetries(0))
func (client AccountClient) With(options ...Option) (*AccountClient, error) {
	chosen, err := client.settings().with(options)
	if err != nil {
		return nil, err
	}

	return accountClientOf(client.key(), chosen), nil
}

// Format prints the client's type and its base URL, never its key, under
// every verb.
func (client AccountClient) Format(state fmt.State, verb rune) {
	client.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (client AccountClient) LogValue() slog.Value {
	return client.shown().logValue()
}

// An AccountClient that no constructor made has no settings.
func (client AccountClient) shown() shown {
	if client.settings == nil {
		return shown{typeName: "AccountClient"}
	}

	return shown{typeName: "AccountClient", named: []namedValue{valueOf("BaseURL", client.settings().baseURL)}}
}

func (client AccountClient) calls() caller {
	return callerOf(client.key, client.settings())
}

func accountClientOf(key string, chosen settings) *AccountClient {
	if chosen.baseURL == "" {
		chosen.baseURL, chosen.host = defaultBaseURL, defaultHost
	}

	client := &AccountClient{key: func() string { return key }, settings: func() settings { return chosen }}
	client.Servers = &ServersResource{calls: client.calls, Tokens: &ServerTokensResource{calls: client.calls}}
	client.Domains = &DomainsResource{calls: client.calls}
	client.TrackingDomains = &TrackingDomainsResource{calls: client.calls}
	client.Erasures = &ErasuresResource{calls: client.calls}

	return client
}
