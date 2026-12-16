package json

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"reflect"
	"strconv"
	"unicode/utf8"
)

// Whether Read fails on a name that no field has, which v2 skips. The tests
// against the real API set it before their first read, so that a key that
// the SDK skips fails them.
//
//nolint:gochecknoglobals // a seam that only the integration tests' build sets
var rejectUnknownMembers bool

// Read reads body into value as encoding/json/v2 does, so it refuses a byte
// order mark, a name repeated in an object, a whole number with a fraction
// or an exponent or past its type, and anything but whitespace after the
// value. It refuses malformed UTF-8 too, and reads the escape of a lone
// surrogate as U+FFFD. It reads a time only in the API's form, in UTC, and
// an empty list or map as nil.
func Read[T any](body []byte, value *T) error {
	offset := malformed(body)
	if offset < len(body) {
		return jsonError("malformed UTF-8 at byte " + strconv.Itoa(offset))
	}

	// The option lets the escape of a lone surrogate through as U+FFFD. The
	// body holds no malformed UTF-8 for it to replace.
	err := jsonv2.Unmarshal(body, value, jsontext.AllowInvalidUTF8(true),
		jsonv2.RejectUnknownMembers(rejectUnknownMembers), jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(readTime)))
	if err != nil {
		return readRefusal(reflect.TypeFor[T](), err)
	}

	withoutEmpties(reflect.ValueOf(value).Elem())

	return nil
}

// v2 reads [] and {} as an empty list and map, which a literal that leaves
// them out holds as nil, so that two answers of the same JSON, and a test's
// own literal, are equal under reflect.DeepEqual. A value that an interface
// holds itself, rather than through a pointer, cannot be set, and stays as
// v2 read it.
func withoutEmpties(value reflect.Value) {
	kind := value.Kind()

	// The Elem of a nil pointer or interface is the zero Value, whose kind
	// is Invalid, so the walk ends there.
	if kind == reflect.Pointer || kind == reflect.Interface {
		withoutEmpties(value.Elem())
	}

	if kind == reflect.Struct {
		for _, field := range value.Fields() {
			withoutEmpties(field)
		}
	}

	if kind == reflect.Slice || kind == reflect.Map {
		emptied(value)
	}
}

func emptied(list reflect.Value) {
	if holdsLists(list.Type().Elem()) {
		for _, element := range list.Seq2() {
			withoutEmpties(element)
		}
	}

	if list.Len() == 0 && list.CanSet() {
		list.SetZero()
	}
}

// A list of bytes, such as a jsontext.Value, holds nothing to empty, and
// walking it costs an allocation a byte. An interface element holds only
// what v2 made of JSON: maps and lists that an interface holds itself, which
// no walk can set.
func holdsLists(element reflect.Type) bool {
	kind := element.Kind()

	return kind == reflect.Pointer || kind == reflect.Struct || kind == reflect.Slice || kind == reflect.Map
}

// The offset of the first byte that is no part of a UTF-8 character, or the
// length of body when there is none. Ranging over string(body) copies the
// body, so a body that is UTF-8 throughout skips it.
func malformed(body []byte) int {
	if !utf8.Valid(body) {
		for offset, character := range string(body) {
			if character != utf8.RuneError {
				continue
			}

			_, size := utf8.DecodeRune(body[offset:])
			if size == 1 {
				return offset
			}
		}
	}

	return len(body)
}
