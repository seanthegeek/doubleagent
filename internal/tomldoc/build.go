package tomldoc

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// newSyntaxError words a reader failure as this package's own error, naming
// the line and column when the reader gave them, keeping the reader's error
// as its cause.
func newSyntaxError(err error) error {
	var parseErr toml.ParseError
	if errors.As(err, &parseErr) {
		return &Error{cause: err,
			text: fmt.Sprintf("invalid TOML at line %d, column %d: %s", parseErr.Position.Line,
				parseErr.Position.Col, parseErr.Message)}
	}
	return &Error{text: "invalid TOML: " + err.Error(), cause: err}
}

// decode runs the reader. The reader turns its own parse failures into
// errors but lets a panic from a defect of its own through; that panic
// becomes an error here, so one malformed file cannot stop a run.
func decode(text string) (mapping map[string]any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			mapping, err = nil, &Error{
				text: fmt.Sprintf("invalid TOML: the reader failed on this input: %v", recovered)}
		}
	}()
	if _, err := toml.Decode(text, &mapping); err != nil {
		return nil, newSyntaxError(err)
	}
	return mapping, nil
}

// temporal converts a date or time the reader returned to its RFC 3339
// text, in the forms the reader's own encoder writes: a fraction only when
// it is not zero, without trailing zeros, and Z for a zero offset. The
// reader marks a value without an offset by a zone named for its kind.
func temporal(moment time.Time) Value {
	switch moment.Location().String() {
	case "date-local":
		return Value{kind: KindLocalDate, text: moment.Format(time.DateOnly)}
	case "time-local":
		return Value{kind: KindLocalTime, text: moment.Format("15:04:05.999999999")}
	case "datetime-local":
		return Value{kind: KindLocalDatetime, text: moment.Format("2006-01-02T15:04:05.999999999")}
	}
	return Value{kind: KindDatetime, text: moment.Format(time.RFC3339Nano)}
}

// convertArray converts the elements of an array, an array of tables
// included, in the reader's order, which is the document's.
func convertArray[Element any](items []Element) Value {
	array := Value{kind: KindArray, items: make([]Value, len(items))}
	for i, item := range items {
		array.items[i] = convert(item)
	}
	return array
}

// convert turns a value the reader returned into a Value.
func convert(raw any) Value {
	switch value := raw.(type) {
	case string:
		return Value{kind: KindString, text: value}
	case int64:
		return Value{kind: KindInteger, integer: value}
	case float64:
		return Value{kind: KindFloat, float: value}
	case bool:
		return Value{kind: KindBoolean, boolean: value}
	case time.Time:
		return temporal(value)
	case map[string]any:
		return Value{kind: KindTable, table: sortedTable(value)}
	case []map[string]any:
		return convertArray(value)
	case []any:
		return convertArray(value)
	}
	return Value{kind: KindString, text: fmt.Sprint(raw)}
}

// sortedTable builds a table with its keys in byte order: the reader's map
// keeps no order, and byte order makes the same document give the same
// table on every run.
func sortedTable(raw map[string]any) *Table {
	table := &Table{}
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		table.set(key, convert(raw[key]))
	}
	return table
}

// Parse reads a TOML 1.1 document. The error, an *Error, says where the
// document breaks the TOML rules, with a line and column, or that it is
// larger or nests deeper than this package reads.
func Parse(text string) (*Table, error) {
	if err := checkShape(text); err != nil {
		return nil, err
	}
	// Every CR LF becomes LF before reading, so a multi-line string holds LF
	// however the file ended its lines; TOML lets a reader normalise
	// newlines so.
	mapping, err := decode(strings.ReplaceAll(text, "\r\n", "\n"))
	if err != nil {
		return nil, err
	}
	return sortedTable(mapping), nil
}
