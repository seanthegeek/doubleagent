package openclaw

import (
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/sqlitefile/sqlitetest"
)

// A state database that fails as it is opened or read is one row worded as
// the agent database's are.
func TestAStateDatabaseThatFailsIsOneSQLiteErrorRow(t *testing.T) {
	const rel = ".openclaw/state/openclaw.sqlite"
	tests := []struct {
		name   string
		offset int
		value  byte
		want   string
	}{
		{"a table page of another type", 4096, 0x77,
			"|||0|parser: SQLite error: table backup_runs: malformed database: page 2 has b-tree page type 119"},
		{"a header whose page size is no power of two", 16, 0x03,
			"|||0|parser: SQLite error: malformed database: header page size 768 is not a power of two from 512 to 65536"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := sqlitetest.Build(sqlitetest.Table{Name: "backup_runs",
				SQL: "CREATE TABLE backup_runs (id TEXT, created_at INTEGER, archive_path TEXT, status TEXT, " +
					"manifest_json TEXT)",
				Rows: [][]any{{"r1", 1767225600000, "/b", "ok", nil}}})
			if err != nil {
				t.Fatal(err)
			}
			data[test.offset] = test.value
			home := t.TempDir()
			writeHomeFile(t, home, rel, string(data))
			if got := describedRows(t, home, rel); !slices.Equal(got, []string{test.want}) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
