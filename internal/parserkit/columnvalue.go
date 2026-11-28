package parserkit

import (
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/sqlitefile"
)

// ColumnValue returns a column value as the JSON value of the same type,
// so a row reads as a record does: NULL as null, an integer or float as a
// number, text as a string, and a blob as its row text
// (sqlitefile.Value's String), x'<hex>'.
func ColumnValue(value sqlitefile.Value) jsonvalue.Value {
	switch value.Type {
	case sqlitefile.Integer:
		return jsonvalue.NewInt(value.Int)
	case sqlitefile.Float:
		return jsonvalue.NewFloat(value.Float)
	case sqlitefile.Text, sqlitefile.Blob:
		return jsonvalue.NewString(value.String())
	}
	return jsonvalue.NewNull()
}

// ColumnAbsent reports whether a column value is NULL or empty text, the two
// forms a database writes for a column with nothing in it. An empty blob and
// the number 0 are values.
func ColumnAbsent(value sqlitefile.Value) bool {
	return value.IsNull() || (value.Type == sqlitefile.Text && len(value.Bytes) == 0)
}

// ColumnOrDash returns a column value as row text, "-" for NULL or empty
// text and the value's String for anything else, so 0 is "0" and an empty
// blob is its hex form. It is the form of SettingOrDash for a database row.
func ColumnOrDash(value sqlitefile.Value) string {
	if ColumnAbsent(value) {
		return "-"
	}
	return value.String()
}
