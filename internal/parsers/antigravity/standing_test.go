package antigravity

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// parseRows parses data written at rel under a new home and returns its
// rows whole.
func parseRows(t *testing.T, rel string, data []byte) []timeline.Row {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, filepath.FromSlash(rel))
	if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := osfile.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := &input.Artifact{DiskPath: path, Original: "/h/" + rel, Rel: rel, Home: &input.Home{DiskPath: home}}
	var rows []timeline.Row
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { rows = append(rows, row) }); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestAStandingFilesProblemRowsHaveNoTimeAndItsSettingsTheFilesTime(t *testing.T) {
	const project = ".gemini/config/projects/p.json"
	tests := []struct {
		name, text string
		want       []string // the texts, a setting's at the file's time
		line       int      // the problem row's source line
	}{
		{"a file that is not an object", `[]`, []string{"parser: unreadable " + project}, 0},
		{"a member of the wrong kind beside a setting", `{"permissionGrants": {"v2Migrated": true, "permissionGrants": []}}`,
			[]string{"permission setting: permissionGrants.v2Migrated=true (from " + project + ", file mtime)",
				"parser: permissionGrants.permissionGrants is not a JSON object"}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows := parseRows(t, project, []byte(test.text))
			if len(rows) != len(test.want) {
				t.Fatalf("%d rows, want %d: %v", len(rows), len(test.want), rows)
			}
			for i, row := range rows {
				problem := strings.HasPrefix(row.Text, parserkit.ProblemPrefix)
				switch {
				case row.Text != test.want[i]:
					t.Errorf("row %d text %q, want %q", i, row.Text, test.want[i])
				case problem && (row.TimestampUTC != "" || row.SourceLine != test.line):
					t.Errorf("problem row at %q line %d, want no time and line %d", row.TimestampUTC, row.SourceLine,
						test.line)
				case !problem && row.TimestampUTC == "":
					t.Errorf("setting row %q has no time", row.Text)
				}
			}
		})
	}
}

func TestAProjectFilesProblemRowsCarryTheFolderItsSettingsCarry(t *testing.T) {
	const rel = ".gemini/config/projects/p.json"
	tests := []struct{ name, text, want string }{
		{"a file that names its folder", `{"projectResources": {"resources": [{"folderUri": "file:///srv/p"}]}, ` +
			`"permissionGrants": []}`, "/srv/p"},
		{"a file that names none", `{"permissionGrants": []}`, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows := parseRows(t, rel, []byte(test.text))
			if len(rows) != 1 || rows[0].Text != "parser: permissionGrants is not a JSON object" ||
				rows[0].ProjectPath != test.want {
				t.Errorf("rows %+v, want one problem row in project %q", rows, test.want)
			}
		})
	}
}
