package openclaw

import (
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/sqlitefile/sqlitetest"
)

// A problem met inside a session is a `parser:` row with no time, the
// session's id and working directory and the line it was met at, after the
// session's other rows, whichever store the session is read from.
func TestAProblemInsideASessionComesAfterItsRowsWithNoTime(t *testing.T) {
	const header = `{"type":"session","id":"s1","cwd":"/srv/proj","timestamp":"2026-01-01T00:00:00Z"}`
	const numberContent = `{"type":"message","timestamp":"2026-01-01T00:00:02Z",` +
		`"message":{"role":"assistant","content":5}}`
	const user = `{"type":"message","timestamp":"2026-01-01T00:00:03Z","message":{"role":"user","content":"hi"}}`
	const start = "2026-01-01T00:00:00.000Z|s1|/srv/proj|1|session start:"
	t.Run("a legacy transcript", func(t *testing.T) {
		home := t.TempDir()
		writeHomeFile(t, home, ".openclaw/sessions/s1.jsonl", header+"\n"+numberContent+"\n"+user+"\n")
		want := []string{start, "2026-01-01T00:00:03.000Z|s1|/srv/proj|3|hi",
			"|s1|/srv/proj|2|parser: content is not a JSON array"}
		if got := describedRows(t, home, ".openclaw/sessions/s1.jsonl"); !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("the transcript events of two sessions", func(t *testing.T) {
		data, err := sqlitetest.Build(sqlitetest.Table{Name: "transcript_events",
			SQL: "CREATE TABLE transcript_events (session_id TEXT, seq INTEGER, event_json TEXT, " +
				"created_at INTEGER, event_zstd BLOB)",
			Rows: [][]any{{"s1", 0, header, 1767225600000, nil}, {"s1", 1, "[1]", 1767225601000, nil},
				{"s1", 2, numberContent, 1767225602000, nil}, {"s1", 3, user, 1767225603000, nil},
				{"s2", 0, "[1]", 1767225600000, nil}}})
		if err != nil {
			t.Fatal(err)
		}
		home := t.TempDir()
		writeHomeFile(t, home, agentRel, string(data))
		want := []string{start, "2026-01-01T00:00:03.000Z|s1|/srv/proj|4|hi",
			"|s1|/srv/proj|2|parser: event seq 1 unreadable: not a JSON object",
			"|s1|/srv/proj|3|parser: content is not a JSON array",
			"2026-01-01T00:00:00.000Z|s2||5|session start:", "|s2||5|parser: event seq 0 unreadable: not a JSON object"}
		if got := describedRows(t, home, agentRel); !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("an archive and a cold archive", func(t *testing.T) {
		data, err := sqlitetest.Build(sqlitetest.Table{Name: "session_transcript_archives",
			SQL: "CREATE TABLE session_transcript_archives (session_id TEXT, session_key TEXT, reason TEXT, " +
				"encoding TEXT, archive_name TEXT, created_at INTEGER, archive_blob BLOB)",
			Rows: [][]any{{"s1", nil, "deleted", nil, "a1", 1767225600000, []byte(header + "\n[1]\n")}}},
			sqlitetest.Table{Name: "session_transcript_cold_archives",
				SQL: "CREATE TABLE session_transcript_cold_archives (session_id TEXT, archive_name TEXT, " +
					"archived_at INTEGER, storage TEXT, archive_blob BLOB)",
				Rows: [][]any{{"s2", "c1", 1767225600000, "sqlite", nil}}})
		if err != nil {
			t.Fatal(err)
		}
		home := t.TempDir()
		writeHomeFile(t, home, agentRel, string(data))
		want := []string{"2026-01-01T00:00:00.000Z|s1|/srv/proj|1|session start: archive=deleted name=a1",
			"2026-01-01T00:00:00.000Z|s1|/srv/proj|1|session deleted: s1 archive a1 (from openclaw-agent.sqlite " +
				"session_transcript_archives reason deleted, created_at)",
			"|s1|/srv/proj|1|parser: archive a1 line 2: unparseable line (not a JSON object): [1]",
			"|s2||1|parser: cold archive c1 has no stored bytes"}
		if got := describedRows(t, home, agentRel); !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
