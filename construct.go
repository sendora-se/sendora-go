//go:build !js

package sendora

import (
	"fmt"
	"os"
	"strings"
)

const (
	keyVariable        = "SENDORA_API_TOKEN"
	accountKeyVariable = "SENDORA_ACCOUNT_TOKEN"
	baseURLVariable    = "SENDORA_BASE_URL"
	asciiSpace         = " \t\n\v\f\r"
	keyCharacters      = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-"
)

func newClient(token string, options []Option) (*Client, error) {
	key, chosen, err := configured(token, "token", options)
	if err != nil {
		return nil, err
	}

	return clientOf(key, chosen), nil
}

func newClientFromEnv(options []Option) (*Client, error) {
	key, chosen, err := fromEnvironment(keyVariable, options)
	if err != nil {
		return nil, err
	}

	return clientOf(key, chosen), nil
}

func newAccountClient(token string, options []Option) (*AccountClient, error) {
	key, chosen, err := configured(token, "token", options)
	if err != nil {
		return nil, err
	}

	return accountClientOf(key, chosen), nil
}

func newAccountClientFromEnv(options []Option) (*AccountClient, error) {
	key, chosen, err := fromEnvironment(accountKeyVariable, options)
	if err != nil {
		return nil, err
	}

	return accountClientOf(key, chosen), nil
}

// The key comes first, then each option in turn.
func configured(token, source string, options []Option) (string, settings, error) {
	key, err := keyIn(token, source)
	if err != nil {
		return "", settings{}, err
	}

	chosen, err := defaults().with(options)
	if err != nil {
		return "", settings{}, err
	}

	return key, chosen, nil
}

// An option that sets the base URL wins over the variable, which is then
// not read.
func fromEnvironment(variable string, options []Option) (string, settings, error) {
	token := os.Getenv(variable)
	if token == "" {
		return "", settings{}, fmt.Errorf("%w: %s is unset or empty", ErrInvalidArgument, variable)
	}

	key, chosen, err := configured(token, variable, options)
	if err != nil {
		return "", settings{}, err
	}

	if chosen.baseURL == "" && os.Getenv(baseURLVariable) != "" {
		chosen.baseURL, chosen.host, err = parseBaseURL(os.Getenv(baseURLVariable), baseURLVariable)
		if err != nil {
			return "", settings{}, err
		}
	}

	return key, chosen, nil
}

// A message names the source, the parameter or the variable that the token
// came from, in place of the key.
func keyIn(token, source string) (string, error) {
	key := strings.Trim(token, asciiSpace)
	if key == "" {
		return "", fmt.Errorf("%w: %s is empty", ErrInvalidArgument, source)
	}

	if strings.ContainsFunc(key, notInAKey) {
		return "", fmt.Errorf("%w: %s holds a character that no Sendora key has; check that it was copied whole",
			ErrInvalidArgument, source)
	}

	return key, nil
}

func notInAKey(character rune) bool {
	return !strings.ContainsRune(keyCharacters, character)
}
