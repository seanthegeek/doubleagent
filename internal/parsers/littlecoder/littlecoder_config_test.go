package littlecoder

import (
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit/parsertest"
)

func TestAConfigThatIsNotAnObjectIsAProblemRowWithNoTime(t *testing.T) {
	tests := []struct {
		name, text, want string
		line             int
		timed            bool
	}{
		{"a list", `[]`, "parser: .little-coder/config.json is not a JSON object", 0, false},
		{"cut off", `{`, "parser: .little-coder/config.json is not a JSON object", 0, false},
		{"an object", `{"permission_mode":"ask"}`,
			"permission setting: permission_mode=ask (from .little-coder/config.json, file mtime)", 1, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			rows := parsertest.RowsAt(t, New(), ".little-coder/config.json", test.text)
			if len(rows) != 1 {
				t.Fatalf("got %d rows, want 1: %+v", len(rows), rows)
			}
			row := rows[0]
			if row.Text != test.want || row.SourceLine != test.line || (row.TimestampUTC != "") != test.timed {
				t.Errorf("got %+v", row)
			}
		})
	}
}
