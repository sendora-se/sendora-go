package sendora

import "fmt"

const forABrowser = "GOOS=js builds a program for a browser, where anyone can read its key; use the SDK on a server"

func newClient(string, []Option) (*Client, error) {
	return nil, refusedInABrowser()
}

func newClientFromEnv([]Option) (*Client, error) {
	return nil, refusedInABrowser()
}

func newAccountClient(string, []Option) (*AccountClient, error) {
	return nil, refusedInABrowser()
}

func newAccountClientFromEnv([]Option) (*AccountClient, error) {
	return nil, refusedInABrowser()
}

func refusedInABrowser() error {
	return fmt.Errorf("%w: %s", ErrInvalidArgument, forABrowser)
}
