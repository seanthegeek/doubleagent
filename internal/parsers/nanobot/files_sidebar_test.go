package nanobot

import (
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit/parsertest"
)

func TestASidebarEntryThatIsNotAnObjectIsAnUnparseableRecord(t *testing.T) {
	const rel = ".nanobot/sessions/0123456789abcdef0123456789abcdef/.webui_session_index.json"
	rows := parsertest.RowsAt(t, New(), rel, `{"sessions": [7]}`)
	var got []string
	for _, row := range rows {
		got = append(got, row.Text)
	}
	if want := []string{"parser: unparseable record 1 (not a JSON object): 7"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
