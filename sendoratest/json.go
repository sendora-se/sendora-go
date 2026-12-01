package sendoratest

import "sendora.se/go/sendora/internal/json"

// Every example is the reference's, which the tests read into its type.
func readExample[T any](example string) *T {
	var value T

	err := json.Read([]byte(example), &value)
	if err != nil {
		panic("sendoratest: an example does not read: " + err.Error())
	}

	return &value
}

// The package writes values of its own, but for the strings that a test
// gives an event's options, which fail when they are not UTF-8.
func written(value any) []byte {
	body, err := json.Write(value)
	if err != nil {
		panic("sendoratest: " + err.Error())
	}

	return body
}
