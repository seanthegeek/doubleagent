package parserkit

import "github.com/seanthegeek/doubleagent/internal/sqlitefile"

// NonEmptyColumn returns a column value as row text (sqlitefile.Value's
// String), "" for an empty value: NULL, zero, or empty text or blob.
func NonEmptyColumn(value sqlitefile.Value) string {
	if value.IsEmpty() {
		return ""
	}
	return value.String()
}

// LabelledColumn returns label followed by a column value's row text, or ""
// for an empty value, so an optional field of a row's text is left out
// whole.
func LabelledColumn(label string, value sqlitefile.Value) string {
	if value.IsEmpty() {
		return ""
	}
	return label + value.String()
}
