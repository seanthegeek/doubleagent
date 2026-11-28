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
