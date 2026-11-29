package pi

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit/parsertest"
)

func TestAnAssistantContentPartThatIsNotAnObjectIsReportedAfterTheSessionsRows(t *testing.T) {
	const (
		header    = `{"type":"session","version":3,"id":"abc","timestamp":"2026-10-01T00:00:00Z","cwd":"/srv/proj"}`
		assistant = `{"type":"message","id":"a","timestamp":"2026-10-01T00:00:05Z",` +
			`"message":{"role":"assistant","content":[1,{"type":"text","text":"x"}]}}`
		user = `{"type":"message","id":"b","timestamp":"2026-10-01T00:00:09Z",` +
			`"message":{"role":"user","content":"later"}}`
		problem = "parser: content holds 1 entry that is not a JSON object"
	)
	session := header + "\n" + assistant + "\n" + user + "\n"
	page := string(htmlPage(base64.StdEncoding.EncodeToString(
		[]byte(`{"header":` + header + `,"entries":[` + assistant + "," + user + `]}`))))
	tests := []struct {
		name, rel, text string
		line            int
	}{
		{"a session file", ".pi/agent/sessions/--srv-proj--/2026-10-01T00-00-00-000Z_abc.jsonl", session, 2},
		{"a JSONL export", "session-2026-10-01.jsonl", session, 2},
		{"an HTML export", "pi-session-abc.html", page, 1},
		{"a bug report zip", "pi-bug-report-abc.zip", string(zipOf(t, [2]string{"session.jsonl", session})), 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			rows := parsertest.RowsAt(t, New(), test.rel, test.text)
			later, found := -1, -1
			for i, row := range rows {
				switch row.Text {
				case "later":
					later = i
				case problem:
					found = i
					if row.TimestampUTC != "" || row.SourceLine != test.line || row.SessionID != "abc" ||
						row.ProjectPath != "/srv/proj" {
						t.Errorf("problem row = %+v", row)
					}
				}
			}
			if later < 0 || found < later {
				var texts []string
				for _, row := range rows {
					texts = append(texts, row.Text)
				}
				t.Errorf("want the problem after the user row, got %q", strings.Join(texts, " | "))
			}
		})
	}
}
