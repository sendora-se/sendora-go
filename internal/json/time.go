package json

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"time"
)

// As JavaScript's toISOString writes a time, in UTC with milliseconds.
const isoString = "2006-01-02T15:04:05.000Z"

// time.Parse takes forms that RFC 3339 does not, such as a one-digit hour,
// a comma before the fraction, more than nine of its digits and an offset
// of 24 hours, so a time must also have this form.
var timeForm = regexp.MustCompile(
	`^\d{4}-\d{2}-\d{2}T([01]\d|2[0-3]):[0-5]\d:[0-5]\d(\.\d{1,9})?(Z|[+-]([01]\d|2[0-3]):[0-5]\d)$`)

// As JSON.stringify writes a Date. A formatted time is ASCII, which no
// check of v2's refuses.
func writeTime(value time.Time) ([]byte, error) {
	return []byte(`"` + value.UTC().Format(isoString) + `"`), nil
}

// A string of the API's form, in UTC. Any other kind of value is left to
// v2, which reads null as the zero time and refuses the rest.
func readTime(decoder *jsontext.Decoder, read *time.Time) error {
	if decoder.PeekKind() != '"' {
		return errors.ErrUnsupported
	}

	token, err := decoder.ReadToken()
	if err != nil {
		return fmt.Errorf("reading a time: %w", err)
	}

	text := token.String()

	parsed, err := time.Parse(time.RFC3339Nano, text)
	if !timeForm.MatchString(text) || err != nil {
		// v2 adds the offset and the path, so Read's error names the type
		// expected and where.
		return &jsonv2.SemanticError{GoType: reflect.TypeFor[time.Time]()}
	}

	*read = parsed.UTC()

	return nil
}
