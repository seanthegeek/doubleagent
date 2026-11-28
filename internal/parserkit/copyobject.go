package parserkit

import (
	"slices"

	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
)

// CopyObject returns a new object holding an object's members in their
// order, so setting a key on it leaves the original as it was; a value that
// is not an object gives an empty object.
func CopyObject(object jsonvalue.Value) jsonvalue.Value {
	return jsonvalue.NewObject(object.Members()...)
}

// Without returns a new object holding an object's members other than those
// named by keys, in their order; a value that is not an object gives an
// empty object.
func Without(object jsonvalue.Value, keys ...string) jsonvalue.Value {
	var kept []jsonvalue.Member
	for _, member := range object.Members() {
		if !slices.Contains(keys, member.Key) {
			kept = append(kept, member)
		}
	}
	return jsonvalue.NewObject(kept...)
}
