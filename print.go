package sendora

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

// What a value of the SDK's shows when it is printed or logged: its type's
// name, the values that hold no customer's data, such as a client's base
// URL, and the names of the fields set, never their values, which can.
type shown struct {
	typeName string
	named    []namedValue
	fields   []field
}

type namedValue struct {
	name, value string
}

type field struct {
	name string
	set  bool
}

// The two constructors keep the names that many types share in calls,
// whose arguments goconst leaves alone, where it would count each literal.
func valueOf(name, value string) namedValue {
	return namedValue{name: name, value: value}
}

func fieldOf(name string, set bool) field {
	return field{name: name, set: set}
}

func (value shown) format(state fmt.State, verb rune) {
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb), value.text())
}

func (value shown) logValue() slog.Value {
	attributes := []slog.Attr{slog.String("type", "sendora."+value.typeName)}
	for _, named := range value.named {
		attributes = append(attributes, slog.String(named.name, named.value))
	}

	if names := value.set(); len(names) > 0 {
		attributes = append(attributes, slog.String("set", strings.Join(names, ", ")))
	}

	return slog.GroupValue(attributes...)
}

// As sendora.Client{BaseURL: https://api.sendora.se} or
// sendora.SuppressedRecipient{Address, Reason}.
func (value shown) text() string {
	parts := make([]string, 0, len(value.named)+len(value.fields))
	for _, named := range value.named {
		parts = append(parts, named.name+": "+named.value)
	}

	return "sendora." + value.typeName + "{" + strings.Join(append(parts, value.set()...), ", ") + "}"
}

func (value shown) set() []string {
	var names []string

	for _, member := range value.fields {
		if member.set {
			names = append(names, member.name)
		}
	}

	return names
}

// The ids that a value has, which it shows, since an id holds no customer's
// data.
func ids(pairs ...namedValue) []namedValue {
	return slices.DeleteFunc(pairs, func(pair namedValue) bool { return pair.value == "" })
}

// The id that a field holds, or "" for its null, which ids leaves out.
func held(id *string) string {
	if id == nil {
		return ""
	}

	return *id
}
