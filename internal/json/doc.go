// Package json reads and writes the API's JSON through encoding/json/v2.
// An error gives the problem and a byte's offset, and the path of a value
// of the wrong type. It never quotes the JSON, which can hold a received
// message.
package json
