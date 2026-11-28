package parserkit

import (
	"testing"

	"github.com/seanthegeek/doubleagent/internal/sqlitefile"
)

func TestLabelledColumnLeavesOutAnEmptyColumn(t *testing.T) {
	tests := []struct {
		name  string
		value sqlitefile.Value
		want  string
	}{
		{"NULL", sqlitefile.Value{}, ""},
		{"empty text", sqlitefile.Value{Type: sqlitefile.Text}, ""},
		{"zero", sqlitefile.IntValue(0), ""},
		{"an empty blob", sqlitefile.BlobValue(nil), ""},
		{"text", sqlitefile.Value{Type: sqlitefile.Text, Bytes: []byte("a")}, "id=a"},
		{"a number", sqlitefile.IntValue(7), "id=7"},
		{"a blob", sqlitefile.BlobValue([]byte("b")), "id=" + sqlitefile.BlobValue([]byte("b")).String()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := LabelledColumn("id=", test.value); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
