package pi

import (
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit/parsertest"
)

func TestACrashRecordThatIsNotAnObjectIsAnUnparseableRecord(t *testing.T) {
	rows := parsertest.RowsAt(t, New(), ".pi/agent/crashes.json", `[5]`)
	var got []string
	for _, row := range rows {
		got = append(got, row.Text)
	}
	if want := []string{"parser: unparseable record 1 (not a JSON object): 5"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
