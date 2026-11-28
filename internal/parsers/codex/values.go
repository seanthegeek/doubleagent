package codex

import (
	"slices"

	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
)

// textIn reports whether value is a string among texts.
func textIn(value jsonvalue.Value, texts ...string) bool {
	return value.IsString() && slices.Contains(texts, value.StringValue())
}

// isNullOrZero reports whether value is null, false or a number equal to
// zero: an exit code that reports no failure.
func isNullOrZero(value jsonvalue.Value) bool {
	return value.IsEmpty() && (value.IsNull() || value.IsBool() || value.IsNumber())
}
