package copilotdesktop

import (
	"math"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/sqlitefile"
	"github.com/seanthegeek/doubleagent/internal/timeutil"
)

func TestAColumnTimeReadsBackAsItself(t *testing.T) {
	tests := []struct {
		name  string
		value sqlitefile.Value
	}{
		{"zero", sqlitefile.IntValue(0)},
		{"seconds", sqlitefile.IntValue(1_760_000_000)},
		{"milliseconds", sqlitefile.IntValue(1_760_000_000_123)},
		{"a negative epoch", sqlitefile.IntValue(-1)},
		{"the largest integer", sqlitefile.IntValue(math.MaxInt64)},
		{"the smallest integer", sqlitefile.IntValue(math.MinInt64)},
		{"the last second of year 9999", sqlitefile.IntValue(253_402_300_799)},
		{"the first second of year 1", sqlitefile.IntValue(-62_135_596_800)},
		{"a float with a fraction", sqlitefile.FloatValue(1_760_000_000.5678)},
		{"a negative float", sqlitefile.FloatValue(-0.25)},
		{"a float in milliseconds", sqlitefile.FloatValue(1_760_000_000_123.9)},
		{"an infinite float", sqlitefile.FloatValue(math.Inf(1))},
		{"NaN", sqlitefile.FloatValue(math.NaN())},
		{"ISO text", sqlitefile.TextValue("2026-10-01T09:00:00Z")},
		{"ISO text with an offset", sqlitefile.TextValue("2026-10-01 09:00:00.5+02:00")},
		{"a date alone", sqlitefile.TextValue("2026-10-01")},
		{"digit text", sqlitefile.TextValue("1760000000")},
		{"text that is no time", sqlitefile.TextValue("soon")},
		{"NULL", sqlitefile.Value{}},
		{"a blob", sqlitefile.BlobValue([]byte("1760000000"))},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if stamp := parserkit.ColumnTime(test.value); timeutil.FromText(stamp) != stamp {
				t.Errorf("FromText(%q) = %q, want it unchanged", stamp, timeutil.FromText(stamp))
			}
		})
	}
}
