package antigravity

import (
	"math"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/sqlitefile"
)

func TestASummarysFirstWorkspaceIsReadFromTextOrABlobOnly(t *testing.T) {
	list := `["file:///srv/proj", "file:///other"]`
	tests := []struct {
		name  string
		value sqlitefile.Value
		want  string
	}{
		{"text", sqlitefile.TextValue(list), "/srv/proj"},
		{"a blob", sqlitefile.BlobValue([]byte(list)), "/srv/proj"},
		{"null", sqlitefile.Value{Type: sqlitefile.Null}, ""},
		{"an integer", sqlitefile.IntValue(5), ""},
		{"zero", sqlitefile.IntValue(0), ""},
		{"a real", sqlitefile.FloatValue(1.5), ""},
		{"an infinite real", sqlitefile.FloatValue(math.Inf(1)), ""},
		{"empty text", sqlitefile.TextValue(""), ""},
		{"an object", sqlitefile.TextValue(`{"a": "file:///srv/proj"}`), ""},
		{"a list whose first item is not text", sqlitefile.TextValue(`[1, "file:///srv/proj"]`), ""},
		{"text with a bad byte", sqlitefile.TextValue("[\"file:///srv/a\xff\"]"), "/srv/a�"},
		{"text with a cut sequence", sqlitefile.TextValue("[\"file:///srv/a\xe2\x82b\"]"), "/srv/a��b"},
		{"a blob with a bad byte", sqlitefile.BlobValue([]byte("[\"file:///srv/a\xff\"]")), "/srv/a�"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := firstWorkspace(nil, test.value); got != test.want {
				t.Errorf("firstWorkspace = %q, want %q", got, test.want)
			}
		})
	}
}
