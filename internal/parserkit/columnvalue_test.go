package parserkit

import (
	"testing"

	"github.com/seanthegeek/doubleagent/internal/sqlitefile"
)

func TestColumnOrDashShowsOnlyNullAndEmptyTextAsADash(t *testing.T) {
	tests := []struct {
		name  string
		value sqlitefile.Value
		want  string
	}{
		{"null", sqlitefile.Value{}, "-"},
		{"empty text", sqlitefile.TextValue(""), "-"},
		{"text", sqlitefile.TextValue("on"), "on"},
		{"zero", sqlitefile.IntValue(0), "0"},
		{"a float", sqlitefile.FloatValue(1.5), "1.5"},
		{"an empty blob", sqlitefile.BlobValue(nil), "x''"},
		{"a blob", sqlitefile.BlobValue([]byte{0xab}), "x'ab'"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ColumnOrDash(test.value); got != test.want {
				t.Errorf("ColumnOrDash gives %q, want %q", got, test.want)
			}
		})
	}
}

func TestColumnAbsentIsTrueOnlyForNullAndEmptyText(t *testing.T) {
	cases := []struct {
		name  string
		value sqlitefile.Value
		want  bool
	}{
		{"NULL", sqlitefile.Value{}, true},
		{"empty text", sqlitefile.Value{Type: sqlitefile.Text}, true},
		{"text", sqlitefile.Value{Type: sqlitefile.Text, Bytes: []byte("a")}, false},
		{"empty blob", sqlitefile.Value{Type: sqlitefile.Blob}, false},
		{"zero", sqlitefile.Value{Type: sqlitefile.Integer}, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := ColumnAbsent(test.value); got != test.want {
				t.Errorf("ColumnAbsent = %v, want %v", got, test.want)
			}
		})
	}
}
