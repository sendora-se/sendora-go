package json

import (
	"cmp"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// key stands in a path for a name that the customer chose, such as one of a
// message's metadata.
const key = "<key>"

// A jsonError says what is wrong and where. It quotes no part of the JSON
// or of the value written, either of which can hold a received message.
type jsonError string

func (problem jsonError) Error() string {
	return string(problem)
}

// What Read says for err, which v2 returned for a value of type root: the
// problem, the byte's offset, and the path where v2 gives one.
func readRefusal(root reflect.Type, err error) error {
	problem, offset, pointer := described(err, "malformed JSON", "expected")

	message := problem + " at byte " + strconv.FormatInt(offset, 10)
	if pointer != "" {
		message += ", in " + path(root, pointer)
	}

	return jsonError(message)
}

// What Write says for err, which v2 returned for a value of type root: the
// problem, and the path where v2 gives one. An offset in what Write was
// writing would tell the caller nothing.
func writeRefusal(root reflect.Type, err error) error {
	// A value of the SDK's holds no raw JSON, so the one text that v2
	// refuses to write is a string that is not UTF-8.
	problem, _, pointer := described(err, "malformed UTF-8", "cannot write")
	if pointer != "" {
		problem += " in " + path(root, pointer)
	}

	return jsonError(problem)
}

// The problem that err describes, without v2's message, which quotes the
// JSON, with the byte's offset and the pointer, which can hold the
// customer's names.
func described(err error, malformed, unhandled string) (string, int64, jsontext.Pointer) {
	if syntactic, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		return syntaxProblem(err, malformed), syntactic.ByteOffset, syntactic.JSONPointer
	}

	semantic, _ := errors.AsType[*jsonv2.SemanticError](err)
	// v2 returns no third kind of error, and the empty one keeps a change in
	// v2 from panicking here.
	found := cmp.Or(semantic, &jsonv2.SemanticError{})

	if errors.Is(err, jsonv2.ErrUnknownName) {
		return "a name that no field has", found.ByteOffset, found.JSONPointer
	}

	return fmt.Sprintf("%s %v", unhandled, found.GoType), found.ByteOffset, found.JSONPointer
}

func syntaxProblem(err error, malformed string) string {
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return "unexpected end of JSON"
	}

	if errors.Is(err, jsontext.ErrDuplicateName) {
		return "a repeated name"
	}

	return malformed
}

// The path of pointer in a value of type root, with each name that the
// customer chose as <key>. A struct's fields are the SDK's names, and a
// map's keys the customer's. Below a value whose type does not say what it
// holds, /... stands for the rest, so a path stays as short as the type.
func path(root reflect.Type, pointer jsontext.Pointer) string {
	var built strings.Builder

	current := root

	for token := range pointer.Tokens() {
		if current == nil {
			built.WriteString("/...")

			break
		}

		var shown string

		shown, current = step(current, token)
		built.WriteString("/" + shown)
	}

	return built.String()
}

// How token shows in a path in a value of type current, and the type of
// the value that it names, nil where current does not say.
func step(current reflect.Type, token string) (string, reflect.Type) {
	// The SDK's types hold one pointer at most, for a property that may be
	// null.
	if current.Kind() == reflect.Pointer {
		current = current.Elem()
	}

	// A struct's fields are the SDK's names, whatever methods it has, and v2
	// reads and writes those that an embedded struct promotes as its own.
	if current.Kind() == reflect.Struct {
		fields := reflect.VisibleFields(current)

		named := slices.IndexFunc(fields, func(member reflect.StructField) bool { return jsonName(member) == token })
		if named >= 0 {
			return token, fields[named].Type
		}
	}

	if opaque(current) {
		return key, nil
	}

	if current.Kind() == reflect.Slice || current.Kind() == reflect.Array {
		return token, current.Elem()
	}

	if current.Kind() == reflect.Map {
		return key, current.Elem()
	}

	return key, nil
}

// Whether a value of type current reads or writes itself through a method
// of its own, which alone knows what the value holds. jsontext.Value is
// one, and a slice that holds an object.
func opaque(current reflect.Type) bool {
	methods := []reflect.Type{
		reflect.TypeFor[jsonv2.Marshaler](), reflect.TypeFor[jsonv2.MarshalerTo](),
		reflect.TypeFor[jsonv2.Unmarshaler](), reflect.TypeFor[jsonv2.UnmarshalerFrom](),
	}

	return slices.ContainsFunc(methods, reflect.PointerTo(current).Implements)
}

// The name of a field in JSON: its tag's, or else its own.
func jsonName(member reflect.StructField) string {
	name, _, _ := strings.Cut(member.Tag.Get("json"), ",")

	return cmp.Or(name, member.Name)
}
