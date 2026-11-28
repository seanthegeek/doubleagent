package copilotcli

import (
	"path/filepath"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
)

func TestADamagedStoreProblemRowNamesNoLine(t *testing.T) {
	const rel = ".copilot/session-store.db"
	source, err := osfile.ReadFile(filepath.Join("..", "..", "sqlitefile", "testdata", "sites.db"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		damage func(data []byte) []byte
	}{
		// Byte 100 is the kind of the schema's first b-tree page; 0 is none.
		{"a schema page of no kind", func(data []byte) []byte { data[100] = 0; return data }},
		// Bytes 16 and 17 are the page size, which must be a power of two.
		{"a page size that is no power of two", func(data []byte) []byte { data[16], data[17] = 0, 3; return data }},
		{"a file that is not a database", func([]byte) []byte { return []byte("not a database at all, and long enough") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			path := filepath.Join(home, filepath.FromSlash(rel))
			if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := osfile.WriteFile(path, test.damage(append([]byte(nil), source...)), 0o600); err != nil {
				t.Fatal(err)
			}
			rows := parseFiles(t, home, rel, nil, parserkit.Options{})
			if len(rows) != 1 || rows[0].SourceLine != 0 || rows[0].TimestampUTC != "" {
				t.Errorf("rows %+v, want one problem row at line 0 with no time", rows)
			}
		})
	}
}
