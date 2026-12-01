package json

import (
	jsonv2 "encoding/json/v2"
	"reflect"
)

// Write writes value as encoding/json/v2 does, with each map's keys in the
// order of their bytes. It writes a string and a time as JavaScript's
// JSON.stringify does, a time in UTC with milliseconds, and refuses a
// string that is not UTF-8.
func Write(value any) ([]byte, error) {
	written, err := jsonv2.Marshal(value, jsonv2.Deterministic(true),
		jsonv2.WithMarshalers(jsonv2.MarshalFunc(writeTime)))
	if err != nil {
		return nil, writeRefusal(reflect.TypeOf(value), err)
	}

	return written, nil
}
